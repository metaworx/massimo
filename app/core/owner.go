// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package core

// The server's users as the app makes them, with the store alone, as
// massimo user does on a box (internal/server, useradmin.go): the first owner, which
// no HTTP request of the phone's server makes, and a new password for a
// user who forgot it (AP MobileApp v2.0, Block 7, D205-C and D206-C). They
// work while the server runs and while it does not.

import (
	"context"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"

	"go.metaworx.ch/massimo/internal/password"
	"go.metaworx.ch/massimo/internal/server"
	"go.metaworx.ch/massimo/internal/store"
)

// errNoOwner is Start's refusal of a data directory whose store has no
// regular user. The app tells it apart by the words "no owner".
var errNoOwner = errors.New("core: the server has no owner; the app makes one first")

// usersWait is how long one call on the users waits for the store.
const usersWait = 30 * time.Second

// hostName is the machine's name, whose server name a new password must
// not contain; the tests give it a fixed one where they need it.
var hostName = os.Hostname

// userAnswer is what a write of the users answers: nothing where it was
// done, else why it was refused, and after a second factor turned off the
// one-time code the next sign-in asks beside the password.
type userAnswer struct {
	Refused string `json:"refused,omitempty"`
	Code    string `json:"code,omitempty"`
	Until   string `json:"code_expires_at,omitempty"`
}

// refusals are the words an answer says a refusal in, by the errors of the
// password rule and of the store.
var refusals = []struct {
	err    error
	reason string
}{
	{password.ErrTooShort, "too_short"},
	{password.ErrTooLong, "too_long"},
	{password.ErrCommon, "common"},
	{password.ErrContext, "context"},
	{store.ErrBadName, "bad_name"},
	{store.ErrUserExists, "name_taken"},
	{store.ErrHasUsers, "owner_exists"},
	{store.ErrNoUser, "no_user"},
}

// answerJSON is what a write answers: a, or for a refusal err's reason.
// Another error is returned as one; no error of them holds a password.
func answerJSON(a userAnswer, err error) (string, error) {
	if err != nil {
		for _, r := range refusals {
			if errors.Is(err, r.err) {
				a = userAnswer{Refused: r.reason}
				break
			}
		}
		if a.Refused == "" {
			return "", fmt.Errorf("core: %w", err)
		}
	}
	b, err := json.Marshal(a)
	if err != nil {
		return "", fmt.Errorf("core: %w", err)
	}
	return string(b), nil
}

// Users is the names of the server's users in dataDir's store, as a JSON
// array, [] where it has none or no store yet. An integration's users are
// none of them.
func Users(dataDir string) (string, error) {
	return guardString(std, "Users", func() (string, error) { return std.users(dataDir) })
}

// CreateOwner makes the server's first owner in dataDir's store, which it
// makes where it is not there, as massimo user add does, only while it has
// no user. It answers {} where it did, else {"refused": why}: too_short,
// too_long, common or context for the password, bad_name or name_taken for
// the name, owner_exists where the server has a user already.
func CreateOwner(dataDir, name, pw string) (string, error) {
	return guardString(std, "CreateOwner", func() (string, error) { return std.createOwner(dataDir, name, pw) })
}

// SetPassword gives the user name a new password, which ends the user's
// sessions, as massimo user passwd does; with secondFactorOff it also
// takes the user's second factor away, as massimo user totp off does,
// where the user has one, and answers the one-time code the next sign-in
// asks beside the password: {"code", "code_expires_at"}. Where the user
// has no factor and the sign-in still asks such a code, left by an earlier
// reset whose code may be lost, it makes a new one, as massimo user totp
// code does, and answers that: a phone has no command line to make it. It
// answers {} where it did no more than set the password, else {"refused":
// why}: as CreateOwner's for the password, and no_user where there is no
// such user.
func SetPassword(dataDir, name, pw string, secondFactorOff bool) (string, error) {
	return guardString(std, "SetPassword", func() (string, error) { return std.setPassword(dataDir, name, pw, secondFactorOff) })
}

// CA is the public key of the server's own certificate authority, in
// dataDir's store: its SubjectPublicKeyInfo in base64, which is what the
// app pins the server on the phone by (AP MobileApp v2.7, Block 25), ""
// without a store. It is derived from the store's keys (store.ReadCAKey),
// so it is there before the server first starts and stays as the
// certificate is made again. No part of the private key leaves the call.
func CA(dataDir string) (string, error) {
	return guardString(std, "CA", func() (string, error) { return std.ca(dataDir) })
}

// guardString is guard for a call that answers a string.
func guardString(h *host, entry string, f func() (string, error)) (out string, err error) {
	err = guard(h, entry, func() (ferr error) {
		out, ferr = f()
		return ferr
	})
	return out, err
}

// withStore runs f with the store of dataDir: the running server's where
// one runs over it, else one opened and closed for the call. It holds the
// lifecycle lock, so that no Start or Stop comes between.
func (h *host) withStore(dataDir string, f func(ctx context.Context, a server.UserAdmin) error) error {
	if dataDir == "" {
		return errors.New("no data directory")
	}
	h.lifecycle.Lock()
	defer h.lifecycle.Unlock()
	h.mu.Lock()
	var st *store.Store
	if r := h.run; r != nil && r.dataDir == dataDir {
		st = r.store
	}
	version := h.version
	h.mu.Unlock()
	if st == nil {
		opened, err := store.Open(dataDir, store.Options{Version: versionString(version), Logger: h.log()})
		if err != nil {
			return err
		}
		defer func() {
			if err := opened.Close(); err != nil {
				h.log().Debug("core: the store was not closed cleanly", "error", err)
			}
		}()
		st = opened
	}
	host, _ := hostName()
	ctx, cancel := context.WithTimeout(context.Background(), usersWait)
	defer cancel()
	return f(ctx, server.UserAdmin{Store: st, Host: host, Warn: func(what string, err error) {
		h.log().Warn("core: "+what, "error", err)
	}})
}

// hasStore reports whether dataDir holds a store.
func hasStore(dataDir string) (bool, error) {
	_, err := os.Stat(store.Path(dataDir))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

// requireOwner refuses a data directory without a regular user: the
// phone's server never runs open (D205-C). The store is not made to ask.
// The caller holds the lifecycle lock.
func (h *host) requireOwner(dataDir string) error {
	there, err := hasStore(dataDir)
	if err != nil {
		return fmt.Errorf("core: %w", err)
	}
	if !there {
		return errNoOwner
	}
	st, err := store.Open(dataDir, store.Options{Version: versionString(h.version), Logger: h.log()})
	if err != nil {
		return fmt.Errorf("core: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), usersWait)
	defer cancel()
	n, err := st.CountUsers(ctx)
	if cerr := st.Close(); cerr != nil {
		h.log().Debug("core: the store was not closed cleanly", "error", cerr)
	}
	if err != nil {
		return fmt.Errorf("core: %w", err)
	}
	if n == 0 {
		return errNoOwner
	}
	return nil
}

// usersFailed logs what a call on the users failed with, where it did: the
// add-on's log of the call names only the class of what the library throws,
// one for every error, so that a full disk and a damaged store would look
// alike there. A refusal is an answer and no failure. No error of these calls
// holds a password.
func (h *host) usersFailed(call string, err *error) {
	if *err != nil {
		h.log().Warn("core: a call on the users failed", "call", call, "error", *err)
	}
}

// users is Users.
func (h *host) users(dataDir string) (_ string, err error) {
	defer h.usersFailed("Users", &err)
	there, err := hasStore(dataDir)
	if err != nil {
		return "", fmt.Errorf("core: %w", err)
	}
	names := []string{}
	if there {
		err = h.withStore(dataDir, func(ctx context.Context, a server.UserAdmin) error {
			all, err := a.Store.Users(ctx)
			for _, u := range all {
				if u.IntegrationID == 0 {
					names = append(names, u.Name)
				}
			}
			return err
		})
		if err != nil {
			return "", fmt.Errorf("core: %w", err)
		}
	}
	b, err := json.Marshal(names)
	if err != nil {
		return "", fmt.Errorf("core: %w", err)
	}
	return string(b), nil
}

// createOwner is CreateOwner.
func (h *host) createOwner(dataDir, name, pw string) (_ string, err error) {
	defer h.usersFailed("CreateOwner", &err)
	err = h.withStore(dataDir, func(ctx context.Context, a server.UserAdmin) error {
		_, err := a.AddFirstOwner(ctx, name, pw)
		return err
	})
	return answerJSON(userAnswer{}, err)
}

// factorOff takes us's second factor away and returns the code the next
// sign-in asks beside the password, "" where it asks none. A user without
// a factor whose sign-in still asks a code, good, expired or void (an
// earlier reset's), gets a new one.
func factorOff(ctx context.Context, a server.UserAdmin, us store.User) (string, store.SetupCode, error) {
	if us.HasFactor {
		code, c, err := a.ResetFactor(ctx, us)
		if !errors.Is(err, store.ErrNoFactor) {
			return code, c, err
		}
		// taken away meanwhile, which may have left a code
	}
	c, has, err := a.Store.SetupCodeOf(ctx, us.ID)
	if err != nil || !has || !c.AtSignIn {
		return "", store.SetupCode{}, err
	}
	code, c, err := a.NewCode(ctx, us)
	if errors.Is(err, store.ErrHasFactor) {
		return "", store.SetupCode{}, nil // a new factor was set up meanwhile, which the code is not for
	}
	return code, c, err
}

// setPassword is SetPassword.
func (h *host) setPassword(dataDir, name, pw string, secondFactorOff bool) (_ string, err error) {
	defer h.usersFailed("SetPassword", &err)
	var answer userAnswer
	err = h.withStore(dataDir, func(ctx context.Context, a server.UserAdmin) error {
		us, ok, err := a.Store.User(ctx, name)
		if err != nil {
			return err
		}
		if !ok || us.IntegrationID != 0 {
			return fmt.Errorf("%w: %s", store.ErrNoUser, store.NormalName(name))
		}
		if err := a.SetPassword(ctx, us, pw); err != nil {
			return err
		}
		if !secondFactorOff {
			return nil
		}
		code, c, err := factorOff(ctx, a, us)
		if err != nil {
			return fmt.Errorf("the password is set, but the second factor was not turned off: %w", err)
		}
		if code != "" {
			answer = userAnswer{Code: code, Until: c.ExpiresAt.UTC().Format(time.RFC3339)}
		}
		return nil
	})
	return answerJSON(answer, err)
}

func (h *host) ca(dataDir string) (string, error) {
	if dataDir == "" {
		return "", errors.New("core: no data directory")
	}
	key, err := store.ReadCAKey(dataDir)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("core: %w", err)
	}
	spki, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		return "", fmt.Errorf("core: %w", err)
	}
	return base64.StdEncoding.EncodeToString(spki), nil
}
