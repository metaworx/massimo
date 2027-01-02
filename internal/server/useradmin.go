// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// useradmin.go is what massimo user (cmd/massimo) and the phone's own
// server (app/core) do to users with the store alone, on the server's
// machine and beside a running server thanks to WAL: the rule a new
// password is held to, the first owner, a new password, the reset of a
// second factor, and the audit row and log line that each change of a user
// writes (docs/store.md section 6, "The commands"). The audit records them
// with no user and the remote "cli".

package server

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/password"
	"go.metaworx.ch/massimo/internal/store"
)

// UserAdmin changes the users of Store.
type UserAdmin struct {
	Store *store.Store
	// Host is the machine's host name (os.Hostname), whose server name a
	// new password must not contain (password.HostWord); "" for none.
	Host string
	// Warn, where set, is told of an audit row or a log line that could
	// not be written; the change stands.
	Warn func(what string, err error)
}

// CheckUserPassword holds a new password to the rule of internal/password
// (AP PasswordRules, D50-A): names are the user's names, which it must not
// contain, beside the machine's host name.
func CheckUserPassword(host, pw string, names ...string) error {
	return password.Check(pw, append(names[:len(names):len(names)], password.HostWord(host))...)
}

// AddFirstOwner makes the server's first owner, the user name with the
// password pw, only while it has no regular user (store.ErrHasUsers).
func (a UserAdmin) AddFirstOwner(ctx context.Context, name, pw string) (store.User, error) {
	if err := CheckUserPassword(a.Host, pw, name); err != nil {
		return store.User{}, err
	}
	created, err := a.Store.AddFirstCommandOwner(ctx, store.User{Name: name}, pw)
	a.Audit(ctx, "user.add", "user:"+store.NormalName(name), map[string]any{"role": store.RoleOwner, "password": true}, err)
	if err != nil {
		return store.User{}, err
	}
	if _, err := a.TellOpenSetup(ctx, created); err != nil {
		a.warn("what was set up before this user not read", err)
	}
	return created, nil
}

// SetPassword gives us a new password and ends the user's sessions in the
// same write, as massimo user passwd does: the password is not stored
// unless they are ended with it.
func (a UserAdmin) SetPassword(ctx context.Context, us store.User, pw string) error {
	if err := CheckUserPassword(a.Host, pw, us.Name, us.DisplayName); err != nil {
		return err
	}
	// written on the box: it waits for nothing of the mail settings
	err := a.Store.SetPasswordOpaque(ctx, us.Name, pw, store.FromBox, store.EndSessions)
	a.Audit(ctx, "user.update", "user:"+us.Name, map[string]any{"password": true}, err)
	return err
}

// ResetFactor takes us's second factor away as massimo user totp off
// does: the factor and its recovery codes go, the sessions end, API keys
// stay, and the code returned is asked at the next sign-in beside the
// password, shown this once (store.ResetFactor, store.ErrNoFactor). The
// user is told of the reset until it is settled (D93-A, D94-C).
func (a UserAdmin) ResetFactor(ctx context.Context, us store.User) (string, store.SetupCode, error) {
	code, c, err := a.Store.ResetFactor(ctx, us.ID)
	// second_factor.reset, as a reset through the API is.
	a.Audit(ctx, "second_factor.reset", "user:"+us.Name, nil, err)
	if err != nil {
		return "", store.SetupCode{}, err
	}
	if err := a.Store.InsertEvent(ctx, CommandLineFactorReset(us.Name)); err != nil {
		a.warn("log line not written", err)
	}
	return code, c, nil
}

// NewCode makes a new one-time code for us, in place of any it had, as
// massimo user totp code does: it keeps what the one before asked of the
// sign-in, so that it serves for a code lost or expired (AP SecondFactor
// v1.12, Block 14; store.ErrHasFactor for a user with a factor whose code
// takes no password's place). The code is returned to be shown this once.
func (a UserAdmin) NewCode(ctx context.Context, us store.User) (string, store.SetupCode, error) {
	code, c, err := a.Store.MakeSetupCode(ctx, us.ID, store.SetupCodeUse{})
	a.Audit(ctx, "second_factor.code", "user:"+us.Name, nil, err)
	return code, c, err
}

// TellOpenSetup writes, where anything was set up before the first
// regular user, created, and still works (store.OpenSetup), the log's
// open_setup line at warn, as the server writes it for its first owner
// (opensetup.go), made on the server's machine; it
// stays a log alert until a person marks it seen. It returns what was set
// up, for the caller to say.
func (a UserAdmin) TellOpenSetup(ctx context.Context, created store.User) (store.OpenSetup, error) {
	set, err := a.Store.OpenSetup(ctx)
	if err != nil || set.Empty() {
		return set, err
	}
	now := time.Now()
	summary := OpenSetupSummary(created.Name, created.Role, set, "cli")
	data, _ := json.Marshal(map[string]any{"kind": "open_setup", "source": "system", "level": "warn", "summary": summary, "time": now})
	if err := a.Store.InsertEvent(ctx, store.Event{Kind: "open_setup", Source: "system", Level: store.LevelWarn, Time: now, Data: data}); err != nil {
		a.warn("log line not written", err)
	}
	return set, nil
}

// Audit writes the audit row of action on target ("user:name") with
// detail, never a secret, and on success the change's line of the log.
func (a UserAdmin) Audit(ctx context.Context, action, target string, detail map[string]any, err error) {
	if detail == nil {
		detail = map[string]any{}
	}
	result := store.ResultOK
	if err != nil {
		result, detail["error"] = store.ResultFailed, err.Error()
	}
	raw, _ := json.Marshal(detail)
	if _, aerr := a.Store.Audit(ctx, store.AuditEntry{Remote: store.RemoteCLI, Action: action, Target: target, Detail: raw, Result: result}); aerr != nil {
		a.warn("audit row not written", aerr)
	}
	if err == nil {
		a.logChange(ctx, action, target, detail)
	}
}

// logChange writes the change's line of the log (AP Logging v1.1,
// Block 6), as the server writes one beside an audit row: a line of the
// server's under Configuration, made by the command line, naming the
// user it concerns as they are then; never a secret.
func (a UserAdmin) logChange(ctx context.Context, action, target string, detail map[string]any) {
	summary := map[string]any{"action": action, "target": target, "via": "cli", "set": detail}
	if name, ok := strings.CutPrefix(target, "user:"); ok {
		if us, found, err := a.Store.User(ctx, name); err == nil && found {
			summary["subject"] = map[string]any{"id": us.ID, "uuid": us.UUID, "name": us.Name, "display_name": us.DisplayName, "role": us.Role}
		}
	}
	if err := a.Store.InsertEvent(ctx, changeEvent(summary)); err != nil {
		a.warn("log line not written", err)
	}
}

// CommandLineChange is the change's line of the log for an action of the
// command line that concerns no one user, for a command that writes it in
// the change's own transaction.
func CommandLineChange(action, target string, detail map[string]any) store.Event {
	return changeEvent(map[string]any{"action": action, "target": target, "via": "cli", "set": detail})
}

func changeEvent(summary map[string]any) store.Event {
	now := time.Now()
	data, _ := json.Marshal(map[string]any{"kind": "change", "source": "config", "level": "info", "summary": summary, "time": now})
	return store.Event{Kind: "change", Source: "config", Level: store.LevelInfo, Time: now, Data: data}
}

func (a UserAdmin) warn(what string, err error) {
	if a.Warn != nil {
		a.Warn(what, err)
	}
}
