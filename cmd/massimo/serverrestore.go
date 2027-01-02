// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

// massimo server restore <file|id> -scope <list> -key <file> [-identity]
// [-identity-key <file>] [-env] [-tls] [-plan]: a server backup restored by scope (AP
// ServerBackup v1.0, Block 5; docs/store.md, "Restore by scope"). Through
// a running serve, its API with MASSIMO_API_TOKEN, where one answers, a
// file uploaded first, so that the restore is that server's, which then
// restarts; on the store otherwise, with serve stopped. The key is read
// into memory and written nowhere. A new box, a store without a regular
// user and without a key (Block 11), takes no backup of itself first,
// which it has nothing to keep in and no key to encrypt for, and says so
// on standard error: on the store the restore then counts the users again
// in its transaction (serverbackup.RestoreOptions.NoUsers), and through
// an open serve it goes by the first owner's window's routes
// (/api/v1/setup/backup…), which take every scope.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/term"

	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/serve"
	"go.metaworx.ch/massimo/internal/serverbackup"
	"go.metaworx.ch/massimo/internal/store"
)

// maxKeyFile bounds the key file a restore reads.
const maxKeyFile = 1 << 20

// restoreArgs are server restore's options.
type restoreArgs struct {
	scopes   []string
	keyFile  string
	identity bool
	env      bool
	tls      bool
	plan     bool
	// force restores the accounts of a backup from before the box's key,
	// once their list is confirmed (store.AccountsOnly).
	force bool
	// identityKeyFile names a key file, identity.key or opaque.key, of the
	// box the backup is of, for a backup that holds none (AP ServerTrust
	// v1.1, Block 2).
	identityKeyFile string
}

// cliCube is a Cube of a restore or its plan.
type cliCube struct {
	Serial string `json:"serial"`
	Name   string `json:"name"`
	Live   bool   `json:"live"`
	Backup string `json:"backup"`
}

// cliRestore is a restore's plan or its outcome, as the API answers it
// and the command prints it.
type cliRestore struct {
	Backup struct {
		UUID   string    `json:"uuid"`
		Time   time.Time `json:"time"`
		Label  string    `json:"label"`
		Schema int       `json:"schema"`
	} `json:"backup"`
	Identity struct {
		ThisBox     bool   `json:"this_box"`
		Fingerprint string `json:"fingerprint"`
		Answers     *bool  `json:"answers"`
	} `json:"identity"`
	Migrated bool                       `json:"migrated"`
	Scopes   []string                   `json:"scopes"`
	Serials  []string                   `json:"serials"`
	Cubes    []cliCube                  `json:"cubes"`
	Files    []serverbackup.PlannedFile `json:"files"`
	Keys     serverbackup.PlanKeys      `json:"keys"`
	Report   store.RestoreReport        `json:"report"`
	Refused  string                     `json:"refused"`
	// Restricted is a backup from before the box's key
	// (serverbackup.RestorePlan.Restricted).
	Restricted bool `json:"restricted"`
	Restart    struct {
		Started bool   `json:"started"`
		By      string `json:"by"`
		Blocked string `json:"blocked"`
	} `json:"restart"`
	Before     string     `json:"before_backup"`
	BeforeTime *time.Time `json:"before_backup_time"`
	At         *time.Time `json:"restored_at"`
	Error      string     `json:"error"`
}

// readKeyFile reads a key file into memory and checks that it holds a
// key; it is never written.
func readKeyFile(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxKeyFile+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxKeyFile {
		return nil, errors.New("the key file is too long")
	}
	if _, err := serverbackup.ParseIdentities(b); err != nil {
		return nil, err
	}
	return b, nil
}

// readIdentityKeyFile reads the key file named by -identity-key into
// memory and checks that it is one; it is never written by this command.
func readIdentityKeyFile(path string) ([]byte, error) {
	if path == "" {
		return nil, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("-identity-key: %w", err)
	}
	if _, err := store.ParseIdentityKey(b); err != nil {
		return nil, fmt.Errorf("-identity-key %s: %w", path, err)
	}
	return b, nil
}

// restore is massimo server restore: ref a backup file, or a backup's id
// as massimo server backups lists it.
func (c *backupCLI) restore(ctx context.Context, ref string, a restoreArgs) error {
	key, err := readKeyFile(a.keyFile)
	if err != nil {
		return fmt.Errorf("server restore: %w", err)
	}
	idKey, err := readIdentityKeyFile(a.identityKeyFile)
	if err != nil {
		return fmt.Errorf("server restore: %w", err)
	}
	if _, err := serverbackup.ParseScopes(a.scopes); err != nil {
		return fmt.Errorf("server restore: %w", err)
	}
	file := ""
	if fi, err := os.Stat(ref); err == nil && fi.Mode().IsRegular() {
		file = ref
	}
	if c.api != nil {
		return c.restoreThroughServe(ctx, ref, file, key, idKey, a)
	}
	uuid := ""
	if file == "" {
		if uuid, err = c.resolve(ctx, ref); err != nil {
			return fmt.Errorf("server restore: %w", err)
		}
	}
	unlock, err := c.lockJobs(ctx, cmdServerRestore)
	if err != nil {
		return err
	}
	defer unlock()
	// A restore replaces scopes of the store: it needs the store alone,
	// never beside a serve this command did not find. A plan only reads.
	var st *store.Store
	if a.plan {
		st, err = c.open(true)
	} else if st, err = store.OpenAlone(c.dir, store.Options{Version: versionString(), Logger: c.log}); errors.Is(err, store.ErrInUse) {
		return fmt.Errorf("server restore: %w; where serve runs, the restore goes through it: check that it answers and that %s names this store, "+
			"or stop it and restore on the store", err, tokenVar)
	} else if err != nil {
		err = storeError(c.dir, err)
	}
	if err != nil {
		return err
	}
	defer st.Close()
	// the store itself, serve stopped: the one restore that is on the box
	o := serverbackup.RestoreOptions{OnBox: true, Backup: uuid, File: file, Key: key, Scopes: a.scopes, Identity: a.identity, IdentityKey: idKey, Env: a.env, TLS: a.tls,
		TLSPlace: serve.RestoreTLSPlace(serve.TLS{Mode: os.Getenv(env.TLS), Cert: os.Getenv(env.TLSCert), Key: os.Getenv(env.TLSKey)}, c.dir)}
	cat := c.catalogue(st)
	if a.plan {
		p, err := cat.Plan(ctx, o)
		if err != nil {
			return fmt.Errorf("server restore: %w", err)
		}
		c.printRestore(planOf(p, st), true)
		return nil
	}
	fresh, err := freshStore(ctx, st, cat)
	if err != nil {
		return fmt.Errorf("server restore: %w", err)
	}
	if fresh {
		o.NoBackupFirst, o.NoUsers, o.NoData = true, true, true
		fmt.Fprintln(c.notes(), newBoxNote)
	}
	if sel, _ := serverbackup.ParseScopes(o.Scopes); sel.Has(serverbackup.ScopeUsers) || sel.Has(serverbackup.ScopeIntegrations) {
		p, err := cat.Plan(ctx, o)
		if err != nil {
			return fmt.Errorf("server restore: %w", err)
		}
		if p.Restricted && p.Refused == "" && p.Report.AccountsOnly != nil {
			if o.AccountsConfirm, err = c.confirmAccounts(*p.Report.AccountsOnly, a.force); err != nil {
				return fmt.Errorf("server restore: %w", err)
			}
		}
	}
	res, err := cat.Restore(ctx, o)
	if errors.Is(err, store.ErrRestoreMissing) {
		c.printMissing(res.Report)
	}
	if !res.Committed {
		return fmt.Errorf("server restore: %w", err)
	}
	r := cliRestore{Scopes: res.Selection.Scopes, Serials: res.Selection.Serials, Files: res.Files, Report: res.Report, Before: res.Before.UUID}
	for _, cb := range res.Report.Cubes {
		r.Cubes = append(r.Cubes, cliCube{Serial: cb.Serial, Name: cb.Name, Live: cb.Live, Backup: cb.Backup})
	}
	r.Restart.Blocked = "no serve runs; start it"
	c.printRestore(r, false)
	if err != nil {
		return fmt.Errorf("server restore: %w", err)
	}
	return nil
}

// newBoxNote is what server restore says on standard error of a new box.
const newBoxNote = "server restore: a new box, without a regular user, a key, a Cube, a room or an integration: no backup of it is taken first"

// freshStore reports whether st is a new box's: no regular user
// (store.CountUsers), no configured Cube, room or integration
// (store.NewBoxHolds), which a restore without a backup first would lose,
// and no key the backups are encrypted for.
func freshStore(ctx context.Context, st *store.Store, cat *serverbackup.Catalogue) (bool, error) {
	n, err := st.CountUsers(ctx)
	if err != nil || n > 0 {
		return false, err
	}
	if h, err := st.NewBoxHolds(ctx); err != nil || !h.Empty() {
		return false, err
	}
	_, err = cat.Recipients(ctx)
	switch {
	case errors.Is(err, serverbackup.ErrNoKey):
		return true, nil
	case err != nil:
		return false, err
	}
	return false, nil
}

// freshServe reports whether the running serve is a new box's: open, no
// regular user, no configured Cube, room or integration (who is in says
// new_box), and no key of the server's backups. A serve that does not say
// so, for any reason, is none: its own routes then answer.
func (c *backupCLI) freshServe(ctx context.Context) bool {
	var me struct {
		Mode   string `json:"mode"`
		NewBox bool   `json:"new_box"`
	}
	if err := c.api.do(ctx, http.MethodGet, "/api/v1/me", nil, &me); err != nil || me.Mode != "open" || !me.NewBox {
		return false
	}
	var ans struct {
		Keys *int `json:"keys"`
	}
	if err := c.api.do(ctx, http.MethodGet, "/api/v1/server-backups", nil, &ans); err != nil || ans.Keys == nil {
		return false
	}
	return *ans.Keys == 0
}

// planOf is a plan of the catalogue as the command prints it.
func planOf(p serverbackup.RestorePlan, st *store.Store) cliRestore {
	var r cliRestore
	r.Backup.UUID, r.Backup.Time, r.Backup.Label, r.Backup.Schema = p.Manifest.UUID, p.Manifest.Created, p.Manifest.Label, p.Manifest.Schema.Version
	r.Identity.ThisBox, r.Identity.Fingerprint = p.ThisBox, p.Manifest.Node.Fingerprint
	r.Migrated, r.Scopes, r.Serials, r.Files, r.Report, r.Refused = p.Migrated, p.Selection.Scopes, p.Selection.Serials, p.Files, p.Report, p.Refused
	r.Keys, r.Restricted = p.Keys, p.Restricted
	for _, cb := range p.Cubes {
		r.Cubes = append(r.Cubes, cliCube{Serial: cb.Serial, Name: cb.Name, Live: cb.Live})
	}
	return r
}

// restoreThroughServe restores through the API: a file uploaded first,
// and for a plan removed again where the server did not hold it before,
// so that a plan changes nothing.
func (c *backupCLI) restoreThroughServe(ctx context.Context, ref, file string, key, idKey []byte, a restoreArgs) error {
	if c.freshServe(ctx) {
		return c.restoreNewBox(ctx, file, key, idKey, a)
	}
	uuid := ""
	var err error
	if file != "" {
		held := map[string]bool{}
		if a.plan {
			var ans struct {
				Backups []cliBackup `json:"backups"`
			}
			if err := c.api.do(ctx, http.MethodGet, "/api/v1/server-backups", nil, &ans); err != nil {
				return fmt.Errorf("server restore: %w", err)
			}
			for _, b := range ans.Backups {
				held[b.UUID] = true
			}
		}
		var targets []string
		if uuid, targets, err = c.api.upload(ctx, "/api/v1/server-backups/upload", file); err != nil {
			return fmt.Errorf("server restore: the upload: %w", err)
		}
		fmt.Fprintf(c.out, "uploaded %s as %s\n", file, shortBackupID(uuid))
		if a.plan && !held[uuid] {
			defer func() {
				for _, t := range targets {
					path := "/api/v1/server-backups/" + url.PathEscape(uuid) + "/copies/" + url.PathEscape(t)
					if err := c.api.do(context.WithoutCancel(ctx), http.MethodDelete, path, nil, nil); err != nil {
						fmt.Fprintf(c.out, "the upload stays on the server: %v\n", err)
						return
					}
				}
				fmt.Fprintln(c.out, "the upload removed again")
			}()
		}
	} else if uuid, err = c.resolve(ctx, ref); err != nil {
		return fmt.Errorf("server restore: %w", err)
	}
	body := map[string]any{"key_file": string(key), "scopes": a.scopes, "take_identity": a.identity, "env": a.env, "tls": a.tls}
	if idKey != nil {
		body["identity_key"] = string(idKey)
	}
	path := "/api/v1/server-backups/" + url.PathEscape(uuid) + "/restore"
	if a.plan {
		return c.sendRestore(ctx, path+"/plan", body, true)
	}
	err = c.sendRestore(ctx, path, body, false)
	if !unconfirmed(err) {
		return err
	}
	// The server asks for the confirmation of what comes back: read the
	// plan's list, ask for it, and send the restore again with it.
	var p cliRestore
	if err := c.api.do(ctx, http.MethodPost, path+"/plan", body, &p); err != nil {
		return fmt.Errorf("server restore: %w", err)
	}
	if p.Report.AccountsOnly == nil {
		return err
	}
	hash, err := c.confirmAccounts(*p.Report.AccountsOnly, a.force)
	if err != nil {
		return fmt.Errorf("server restore: %w", err)
	}
	body["accounts_confirm"] = hash
	return c.sendRestore(ctx, path, body, false)
}

// unconfirmed reports whether the server refused a restore for want of
// the confirmation of what users and sign-in bring back.
func unconfirmed(err error) bool {
	var ae *apiError
	var ans struct {
		Code string `json:"code"`
	}
	return errors.As(err, &ae) && json.Unmarshal(ae.Body, &ans) == nil && ans.Code == "server_restore_accounts_unconfirmed"
}

// confirmAccountsWords are what confirms a restore of accounts: words of
// their own, so that a habitual y confirms nothing.
const confirmAccountsWords = "restore accounts"

// confirmAccounts lists what a backup from before the box's key brings
// back and returns what confirms it, only with -force and only once the
// words are typed at a terminal (the owner's decision of 2026-12-16,
// D47-B).
func (c *backupCLI) confirmAccounts(a store.AccountsOnly, force bool) (string, error) {
	if !force {
		return "", errors.New("this backup is from before this box's key: users, sign-in and integrations come back from it only without anything to sign in with; " +
			"read what comes back with -plan, then give -force and confirm it, or leave users and integrations out of -scope; nothing is changed")
	}
	terminal := c.isTerminal
	if terminal == nil {
		terminal = isTerminal
	}
	if c.in == nil || !terminal(c.in) {
		return "", errors.New("the confirmation is typed at a terminal, and standard input is none; nothing is changed")
	}
	c.printAccountsOnly(a)
	fmt.Fprintf(c.out, "Type %q to restore them: ", confirmAccountsWords)
	if strings.TrimSpace(readLine(c.in)) != confirmAccountsWords {
		return "", errors.New("not confirmed; nothing is changed")
	}
	return a.Hash, nil
}

// isTerminal reports whether r is a terminal.
func isTerminal(r io.Reader) bool {
	f, ok := r.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

// plainText is a text of a backup as the list shows it: as it is, else
// quoted, so that no control character of it redraws or adds a line of
// what is confirmed.
func plainText(s string) string {
	if strings.IndexFunc(s, func(r rune) bool { return !unicode.IsPrint(r) }) < 0 {
		return s
	}
	return strconv.Quote(s)
}

// plainList is texts of a backup as one, none where there is none.
func plainList(list []string, none string) string {
	if len(list) == 0 {
		return none
	}
	shown := make([]string, len(list))
	for i, s := range list {
		shown[i] = plainText(s)
	}
	return strings.Join(shown, ", ")
}

// printAccountsOnly prints what a restore of a backup from before the
// box's key adds.
func (c *backupCLI) printAccountsOnly(a store.AccountsOnly) {
	fmt.Fprintln(c.out, "This backup is from before this box's key, so nothing of it that lets someone in comes back.")
	fmt.Fprintln(c.out, "What is here stays as it is; only what is missing is added.")
	if len(a.Accounts) == 0 && len(a.Providers) == 0 && len(a.Integrations) == 0 && len(a.Roles) == 0 {
		fmt.Fprintln(c.out, "  nothing is missing")
		return
	}
	if len(a.Accounts) > 0 {
		fmt.Fprintln(c.out, "Accounts, without password, API key, second factor, sign-in or link to a provider:")
		for _, u := range a.Accounts {
			line := plainText(u.Name)
			if u.DisplayName != "" {
				line += fmt.Sprintf(" %q", u.DisplayName)
			}
			line += ", role " + plainText(u.Role)
			if u.RoleName != "" {
				line += fmt.Sprintf(" %q", u.RoleName)
			}
			if u.NewRole {
				line += " (new, without any right)"
			}
			if u.Disabled {
				line += ", disabled"
			}
			if u.ExpiresAt != "" {
				line += ", ends " + plainText(u.ExpiresAt)
			}
			fmt.Fprintln(c.out, "  "+line)
		}
	}
	if len(a.Providers) > 0 {
		fmt.Fprintln(c.out, "Sign-in providers, disabled, without their client secret, creating no accounts:")
		for _, p := range a.Providers {
			fmt.Fprintf(c.out, "  %s %q, issuer %s, client id %s\n", plainText(p.Key), p.Name, plainText(p.Issuer), plainText(p.ClientID))
			fmt.Fprintf(c.out, "    scopes %s; e-mail domains %s; groups claim %s; allowed groups %s\n", plainText(p.Scopes),
				plainList(p.AutoDomains, "any"), plainText(p.GroupsClaim), plainList(p.AllowedGroups, "any"))
		}
	}
	if len(a.Integrations) > 0 {
		fmt.Fprintln(c.out, "Integrations, disabled, without keys and without their links to accounts:")
		for _, g := range a.Integrations {
			fmt.Fprintf(c.out, "  %q (%s), address %s, installation %s, version %s\n", g.Name, plainText(g.Kind), plainText(g.URL), plainText(g.InstanceID), plainText(g.AppVersion))
			fmt.Fprintf(c.out, "    its users: %s\n", plainList(g.Users, "none"))
		}
	}
	if len(a.Roles) > 0 {
		fmt.Fprintf(c.out, "Roles added, without any right: %s\n", plainList(a.Roles, "none"))
	}
}

// restoreNewBox restores through a new box's open serve, by the first
// owner's window's routes: the file handed, then its plan or its restore
// of every scope, no backup taken first; a backup of the catalogue, or
// fewer scopes, are refused, since the routes take a file and every scope.
func (c *backupCLI) restoreNewBox(ctx context.Context, file string, key, idKey []byte, a restoreArgs) error {
	sel, _ := serverbackup.ParseScopes(a.scopes)
	switch {
	case file == "":
		return errors.New("server restore: this server is a new box, without a regular user or a key: it starts from a backup file; give the file")
	case len(sel.Scopes) != len(serverbackup.Scopes) || len(sel.Serials) > 0:
		return errors.New("server restore: this server is a new box, without a regular user or a key: it starts from every scope of the backup; give -scope all")
	}
	fmt.Fprintln(c.notes(), newBoxNote)
	uuid, _, err := c.api.upload(ctx, "/api/v1/setup/backup", file)
	if err != nil {
		return fmt.Errorf("server restore: the upload: %w", err)
	}
	fmt.Fprintf(c.out, "handed %s to the new box as %s, which holds it for an hour\n", file, shortBackupID(uuid))
	// the backup handed, by its uuid: one another client handed since is refused
	body := map[string]any{"backup": uuid, "key_file": string(key), "take_identity": a.identity, "env": a.env, "tls": a.tls}
	if idKey != nil {
		body["identity_key"] = string(idKey)
	}
	path := "/api/v1/setup/backup/restore"
	if a.plan {
		path = "/api/v1/setup/backup/plan"
	}
	return c.sendRestore(ctx, path, body, a.plan)
}

// sendRestore sends a restore or its plan to the server and prints its
// answer: a refusal of the store with what is missing, a failure after
// the store's commit with what was restored.
func (c *backupCLI) sendRestore(ctx context.Context, path string, body map[string]any, plan bool) error {
	var r cliRestore
	err := c.api.do(ctx, http.MethodPost, path, body, &r)
	var ae *apiError
	switch {
	case errors.As(err, &ae) && ae.Status == http.StatusConflict:
		// A refusal of the store names what is missing.
		var refused cliRestore
		if json.Unmarshal(ae.Body, &refused) == nil {
			c.printMissing(refused.Report)
		}
	case errors.As(err, &ae) && ae.Status == http.StatusInternalServerError && !plan:
		// A failure after the store's commit: what was restored, and the
		// restart, all the same.
		if json.Unmarshal(ae.Body, &r) == nil && len(r.Scopes) > 0 {
			c.printRestore(r, false)
		}
	}
	if err != nil {
		return fmt.Errorf("server restore: %w", err)
	}
	c.printRestore(r, plan)
	return nil
}

// upload sends a backup file to the server by the route given, the
// local target's upload or a new box's (/api/v1/setup/backup), and
// answers its uuid and the targets that hold a copy of it.
func (a *serveAPI) upload(ctx context.Context, route, path string) (string, []string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", nil, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return "", nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.base+route, f)
	if err != nil {
		return "", nil, err
	}
	req.ContentLength = fi.Size()
	req.Header.Set("Content-Type", "application/zip")
	if a.token != "" {
		req.Header.Set("Authorization", "Bearer "+a.token)
	}
	resp, err := a.client.Do(req)
	if err != nil {
		return "", nil, fmt.Errorf("the server at %s: %w", a.base, err)
	}
	defer resp.Body.Close()
	var ans struct {
		Backup struct {
			UUID   string `json:"uuid"`
			Copies []struct {
				Target string `json:"target"`
			} `json:"copies"`
		} `json:"backup"`
		Error string `json:"error"`
	}
	json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&ans)
	if resp.StatusCode/100 != 2 {
		return "", nil, fmt.Errorf("the server at %s answered %d: %s", a.base, resp.StatusCode, ans.Error)
	}
	var targets []string
	for _, c := range ans.Backup.Copies {
		targets = append(targets, c.Target)
	}
	return ans.Backup.UUID, targets, nil
}

// printMissing prints the rows a refused restore misses.
func (c *backupCLI) printMissing(rep store.RestoreReport) {
	if len(rep.Missing) == 0 {
		return
	}
	fmt.Fprintln(c.out, "missing here, named by the backup's rows; restore their scopes too:")
	for _, m := range rep.Missing {
		fmt.Fprintf(c.out, "  %s %s (%s), named by %s\n", m.Table, m.Name, m.UUID, m.By)
	}
}

// printKeys prints what a restore does to the box's keys: where the key
// file comes from, the fingerprints before and after, and what changes.
func (c *backupCLI) printKeys(k serverbackup.PlanKeys, plan bool) {
	from := map[serverbackup.KeySource]string{
		serverbackup.KeyFromBackup:    "the backup's key file",
		serverbackup.KeyFromOldBackup: "the backup's opaque.key, a backup made before identity.key",
		serverbackup.KeyFromBox:       "this box's own key file, the one the backup's record names",
		serverbackup.KeyFromFile:      "the key file named by -identity-key",
	}[k.Source]
	if from == "" {
		from = "no key file: the restore of users is refused"
	}
	fmt.Fprintf(c.out, "  key file: from %s\n", from)
	if k.After != nil {
		fmt.Fprintf(c.out, "    CA key %s, signing key %s", k.After.CA, k.After.Signing)
		if k.Changes && k.Before != nil {
			fmt.Fprintf(c.out, " (now %s, %s)", k.Before.CA, k.Before.Signing)
		}
		fmt.Fprintln(c.out)
	}
	if k.FormerAdded > 0 {
		fmt.Fprintf(c.out, "    former keys the backup brings, added to this box's record: %d\n", k.FormerAdded)
	}
	for _, e := range k.Effects {
		fmt.Fprintf(c.out, "    %s\n", e)
	}
}

// printInvalidated says what of the backup stays out since it was removed
// for everybody after the backup was made.
func (c *backupCLI) printInvalidated(inv *store.RestoreInvalidated) {
	if inv == nil {
		return
	}
	day := func(t time.Time) string { return t.Local().Format("2006-01-02") }
	if inv.Passwords != nil {
		fmt.Fprintf(c.out, "passwords from this backup are not restored: they were removed for everybody on %s; a password set here since stays. A user without a linked provider and without a password gets in by a one-time code (massimo user passwd <name> -code); an owner in that state needs the command line on the box.\n", day(*inv.Passwords))
	}
	if inv.Keys != nil {
		fmt.Fprintf(c.out, "API keys from this backup are not restored: they were removed for everybody on %s\n", day(*inv.Keys))
	}
	if inv.Addresses != nil {
		fmt.Fprintf(c.out, "e-mail addresses from this backup come back to be confirmed: everybody was asked to confirm again on %s\n", day(*inv.Addresses))
	}
}

// printRestore prints a plan or a restore's outcome.
func (c *backupCLI) printRestore(r cliRestore, plan bool) {
	if plan {
		who := "this box"
		if !r.Identity.ThisBox {
			who = "another box (" + r.Identity.Fingerprint + ")"
			if r.Identity.Answers != nil && *r.Identity.Answers {
				who += ", which still answers on the network"
			}
		}
		fmt.Fprintf(c.out, "backup %s of %s, made by %s, schema %d", shortBackupID(r.Backup.UUID), r.Backup.Time.Local().Format("2006-01-02 15:04"), who, r.Backup.Schema)
		if r.Migrated {
			fmt.Fprint(c.out, ", migrated to this one's")
		}
		fmt.Fprintf(c.out, " (%s)\n", c.where())
	} else {
		fmt.Fprintf(c.out, "restored %s (%s)\n", strings.Join(r.Scopes, ", "), c.where())
		if r.Before != "" {
			fmt.Fprintf(c.out, "  the store before it is backup %s, pinned for 30 days\n", shortBackupID(r.Before))
		}
		if r.BeforeTime != nil && r.At != nil {
			fmt.Fprintf(c.out, "  what the server wrote from %s to %s is in neither\n", r.BeforeTime.Local().Format("15:04:05"), r.At.Local().Format("15:04:05"))
		}
		if r.Error != "" {
			fmt.Fprintf(c.out, "  but: %s\n", r.Error)
		}
	}
	if len(r.Serials) > 0 {
		fmt.Fprintf(c.out, "  Cubes: %s\n", strings.Join(r.Serials, ", "))
	}
	for _, tb := range r.Report.Tables {
		if tb.Restored == 0 && tb.Removed == 0 {
			continue
		}
		fmt.Fprintf(c.out, "  %-13s %-22s %d from the backup, %d replaced, %d removed", tb.Scope, tb.Table, tb.Restored, tb.Replaced, tb.Removed)
		if tb.KeptRemoved > 0 {
			fmt.Fprintf(c.out, " (%d kept, marked removed)", tb.KeptRemoved)
		}
		fmt.Fprintln(c.out)
	}
	for _, cl := range r.Report.Cleared {
		fmt.Fprintf(c.out, "  %s.%s cleared in %d rows\n", cl.Table, cl.Column, cl.Rows)
	}
	for _, rm := range r.Report.Removed {
		fmt.Fprintf(c.out, "  %s: %d rows removed with what they belonged to\n", rm.Table, rm.Rows)
	}
	if r.Report.Lost > 0 {
		fmt.Fprintf(c.out, "  %d sealed secrets did not open; enter them again\n", r.Report.Lost)
	}
	for _, f := range r.Files {
		fmt.Fprintf(c.out, "  %s → %s", f.Name, f.To)
		if f.Before != "" {
			fmt.Fprintf(c.out, " (the file before: %s)", f.Before)
		}
		fmt.Fprintln(c.out)
	}
	if r.Keys.Taken {
		c.printKeys(r.Keys, plan)
	}
	for _, cb := range r.Cubes {
		switch {
		case plan:
			here := ""
			if cb.Live {
				here = ", here too"
			}
			fmt.Fprintf(c.out, "  Cube %s %q%s\n", cb.Serial, cb.Name, here)
		case cb.Backup != "":
			fmt.Fprintf(c.out, "  Cube %s: restored in the store, not on the Cube; the Cube restore writes its configuration there, with its radio cost\n", cb.Serial)
		}
	}
	c.printMissing(r.Report)
	if off := r.Report.MailOff; off != nil && !plan {
		fmt.Fprintf(c.out, "  mail is off until it is switched on again on the Mail settings card; %d mails wait\n", off.Waiting)
	}
	// only a restore on the store lists them: serve tells their users by mail
	if n := len(r.Report.Untied); n > 0 && !plan {
		fmt.Fprintf(c.out, "  addresses of %d users no longer stand on a sign-in provider's account; no security notice can be queued here, so tell them\n", n)
	}
	c.printInvalidated(r.Report.Invalidated)
	if plan && r.Restricted {
		if r.Report.AccountsOnly != nil {
			c.printAccountsOnly(*r.Report.AccountsOnly)
		} else {
			fmt.Fprintln(c.out, "This backup is from before this box's key, so nothing of it that lets someone in comes back.")
		}
	}
	if slices.Contains(r.Report.LeftOut, store.ScopeUnits) {
		fmt.Fprintln(c.out, "The heating units are not restored: each integration sends its own again.")
	}
	if plan {
		if r.Refused != "" {
			fmt.Fprintf(c.out, "refused: %s\n", r.Refused)
		}
		return
	}
	switch {
	case r.Restart.Started:
		fmt.Fprintf(c.out, "the server restarts (%s)\n", r.Restart.By)
	case r.Restart.Blocked != "":
		fmt.Fprintf(c.out, "the server does not restart by itself: %s\n", r.Restart.Blocked)
	}
}
