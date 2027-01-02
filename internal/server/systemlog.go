// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The server's own lines in the log (AP Logging v1.1, Block 5), source
// system: its start and stop, the settings file read again, a restart, a
// reboot and an update asked for, an update's outcome, the backups and
// their prune, a restore started; each with who asked for it where a
// request did. The log's own prune is written by the store
// (store.pruneEvents). A Cube's new address and its leaving the LAN are
// the Cube's lines (discovery.go).

import (
	"context"
	"encoding/json"
	"maps"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/update"
)

// The settings that remember what the log already said across a
// restart.
const (
	logVersionKey = "log.server_version" // the version of the last start
	logUpdateKey  = "log.update_logged"  // the helper's status time last logged
)

// maxLogValue is how many bytes a log line takes of a value of a request
// or of a provider's answer: anyone who can reach the server writes the
// error of a provider's callback. A sign-in's name has cutName.
const maxLogValue = 200

// cutName is a sign-in's name as the log and the audit keep it: whole up
// to the longest a user may have, so that each user is told of the lines
// of its own, and a longer one cut to something longer than that, so that
// it is no user's. cutBytes ends at a character's start, up to utf8.UTFMax-1 bytes
// before the limit.
func cutName(name string) string { return cutBytes(name, store.MaxUserName+utf8.UTFMax) }

// systemEvent is an event of the server's own: a kind, who asked for it
// (0 for nobody) and what it says in short.
func systemEvent(kind string, userID int64, summary map[string]any) event {
	return event{Kind: kind, Source: "system", Time: time.Now(), userID: userID, Summary: summary}
}

// userIDOfContext is the user of a request's context, 0 for none (the
// bootstrap token, an open server).
func userIDOfContext(ctx context.Context) int64 {
	if p, _ := ctx.Value(principalKey).(*principal); p.named() {
		return p.user.ID
	}
	return 0
}

// emitBy sends a Cube's event with who started it named (logServer does
// the same for the server's).
func (s *Server) emitBy(rt *runtime, ev event) {
	s.nameUser(context.Background(), &ev)
	rt.emit(ev)
}

// noteStop says why the server will stop: a restart, a reboot or an
// update asked for; server_stopping says so.
func (s *Server) noteStop(why string) { s.stopWhy.Store(why) }

// logStarted writes server_started with the version, and the one before
// when it changed, completing the last updates (noteVersionStart); then
// the notes on the settings file the start read, where it found any, as
// a settings_read warning, why "start": server_started settles every
// settings_read warning before it, and a note that stands stays a
// warning across a restart (AP StartConfiguration, D33-A); and an
// update's outcome the helper reported since the last one the log said.
func (s *Server) logStarted(ctx context.Context) {
	version := s.opts.Update.Version // the release's, without the Go details
	if version == "" {
		version = s.opts.Version
	}
	summary := map[string]any{"version": version}
	st := s.opts.Store
	if st != nil && !st.ReadOnly() {
		var before string
		if raw, ok, err := st.Setting(ctx, logVersionKey); err == nil && ok {
			before = jsonString(raw)
		}
		if before != "" && before != version {
			summary["before"] = before
		}
		s.noteVersionStart(ctx, before, version, s.helperStatus())
		if err := st.SetSetting(ctx, logVersionKey, version); err != nil {
			s.log.Debug("log: the version not kept", "error", err)
		}
	}
	s.logServer(systemEvent("server_started", 0, summary))
	if st != nil {
		m, err := st.Maintenance(ctx)
		if err != nil {
			s.log.Error("maintenance mode not read; it counts as on", "error", err)
		}
		if m.On {
			s.log.Warn("maintenance mode is on: the API answers 503; on the box, massimo maintenance off ends it", "since", m.Since)
			on := map[string]any{"proxies_kept": m.KeepProxies}
			if !m.Since.IsZero() {
				on["since"] = m.Since
			}
			s.logServer(maintenanceEvent(true, on))
		}
	}
	if len(s.opts.SettingsNotes) > 0 {
		s.LogSettingsRead(ctx, "start", nil, nil, nil, s.opts.SettingsNotes)
	}
	s.logUpdateResult(ctx)
	s.checkKeyFile(ctx)
	s.initTimeZone(ctx) // the server's time zone, once (timezone.go)
}

// logUpdateResult writes the helper's last outcome, once: a final state
// newer than the one the log said last.
func (s *Server) logUpdateResult(ctx context.Context) {
	st := s.opts.Store
	if s.opts.Update.Status == "" || st == nil || st.ReadOnly() {
		return
	}
	us, err := update.ReadStatus(s.opts.Update.Status)
	if err != nil || us.Time.IsZero() || us.Running() {
		return
	}
	switch us.State {
	case "done", "up-to-date", "failed", "rolled-back":
	default:
		return
	}
	if raw, ok, err := st.Setting(ctx, logUpdateKey); err == nil && ok {
		if last, err := time.Parse(time.RFC3339Nano, jsonString(raw)); err == nil && !us.Time.After(last) {
			return
		}
	}
	ev := systemEvent("update_result", 0, map[string]any{"state": us.State, "from": us.From, "to": us.To, "channel": us.Channel})
	if us.State == "failed" || us.State == "rolled-back" {
		ev.Level, ev.Error = "warn", us.Message
	}
	ev.Time = us.Time
	s.logServer(ev)
	if err := st.SetSetting(ctx, logUpdateKey, us.Time.UTC().Format(time.RFC3339Nano)); err != nil {
		s.log.Debug("log: the update's outcome not kept as logged", "error", err)
	}
}

// logStopping writes server_stopping: why, a restart, a reboot or an
// update asked for, else a stop.
func (s *Server) logStopping() {
	why, _ := s.stopWhy.Load().(string)
	if why == "" {
		why = "stop"
	}
	s.logServer(systemEvent("server_stopping", 0, map[string]any{"why": why}))
}

// LogSettingsRead writes settings_read: the settings file read again,
// why (the file changed, SIGHUP, the API; "start" for the start's
// notes, logStarted), the variables that changed and those that wait
// for the next start, by name, never their values, which may be
// secrets; with who asked for it through the API (ctx). It is at warn
// where the read found what the next start refuses (refused) or a note
// on the file (notes), with both in its error (settingsReadError), so
// that the newest line says all that its read found. The next start
// refuses a setting of the file (cmd/massimo's startchecks.go: a value
// that does not parse, or does not go with another), or the file itself,
// one that does not parse or is there but cannot be read, which changed
// nothing (cmd/massimo's reload.go). A note names a line of the file
// that the read set aside by its number, never its value (env.Note).
func (s *Server) LogSettingsRead(ctx context.Context, why string, changed, pending []string, refused []Refusal, notes []string) {
	c, p := append([]string{}, changed...), append([]string{}, pending...)
	sort.Strings(c)
	sort.Strings(p)
	ev := systemEvent("settings_read", userIDOfContext(ctx), map[string]any{"why": why, "changed": c, "at_next_start": p})
	if text := settingsReadError(refused, notes); text != "" {
		ev.Level, ev.Error = "warn", text
	}
	s.logServer(ev)
}

// settingsReadError is settings_read's error, which keeps the two kinds
// of what a read found apart: the start's texts of what the next start
// refuses after "the next start refuses: ", in its order, then the notes
// on the file after "the settings file: ", in the file's order; each
// list joined by "; ", and the two by "; " where both stand (AP
// StartConfiguration, D3-B). It is "" for neither.
func settingsReadError(refused []Refusal, notes []string) string {
	var parts []string
	if len(refused) > 0 {
		texts := make([]string, len(refused))
		for i, f := range refused {
			texts[i] = f.Error
		}
		parts = append(parts, "the next start refuses: "+strings.Join(texts, "; "))
	}
	if len(notes) > 0 {
		parts = append(parts, "the settings file: "+strings.Join(notes, "; "))
	}
	return strings.Join(parts, "; ")
}

// LogRotated writes log_rotated: serve's log file rotated (internal/
// logfile), why (size, format, sighup, reload), the name the old file has
// now, the rotated files kept and the names of those deleted; at warn,
// with the error, where a step failed.
func (s *Server) LogRotated(why, previous string, kept int, removed []string, err error) {
	ev := systemEvent("log_rotated", 0, map[string]any{"why": why, "previous": previous, "kept": kept, "removed": append([]string{}, removed...)})
	if err != nil {
		ev.Level, ev.Error = "warn", err.Error()
	}
	s.logServer(ev)
}

// logSignIn writes a sign-in (login), or a failed one (login_failed, at
// warn), as a line of the server's that only a user with audit sees: the
// login name, cut since a failed one is whatever was typed, the user where
// known, and the address it came from.
func (s *Server) logSignIn(kind, name string, userID int64, remote string) {
	s.logSignInWith(kind, name, userID, remote, "", "")
}

// logSignInWith is logSignIn with the two fields a second step adds:
// step, what a sign-in that waits for it asks (login_pending: code,
// setup_code, setup or password), and second, how the factor of a sign-in
// that ended passed (login: code, recovery, setup or skip). Neither is
// written where it is empty. The line is built from these fields alone,
// never from the request, so that no code or password gets into it (AP
// SecondFactor, Block 33, D130-A).
func (s *Server) logSignInWith(kind, name string, userID int64, remote, step, second string) {
	ev := event{Kind: kind, Source: "server", Time: time.Now(), userID: userID, audit: true, Summary: map[string]any{"user": cutName(name), "remote": remote}}
	if kind == "login_failed" {
		ev.Level = "warn"
		s.sayWhoseName(ev.Summary, name)
	}
	if step != "" {
		ev.Summary["step"] = step
	}
	if second != "" {
		ev.Summary["second"] = second
	}
	s.logServer(ev)
}

// sayWhoseName adds to the summary of a failed sign-in whose name was
// given: the user's uuid in user_uuid, null for a name that is no user's.
// It is not the line's user, who is the one that did a thing: nobody knows
// who typed the name. The name is looked up whoever's it is, so that the
// time taken does not say which names there are. Where the store cannot
// say, the field is left out, and the line goes by its name (lineUser).
func (s *Server) sayWhoseName(summary map[string]any, name string) {
	if s.opts.Store == nil {
		return
	}
	u, known, err := s.opts.Store.User(context.Background(), name)
	switch {
	case err != nil:
		s.log.Warn("api: the user of a failed sign-in not read", "error", err)
	case known:
		summary["user_uuid"] = u.UUID
	default:
		summary["user_uuid"] = nil
	}
}

// logWrongCode writes a wrong code of the user u as a failed sign-in whose
// step says of what: code for one of a second factor, after a right
// password (AP SecondFactor, D72-A), setup_code for a one-time code.
func (s *Server) logWrongCode(u store.User, remote, step string) {
	s.logServer(event{Kind: "login_failed", Source: "server", Level: "warn", Time: time.Now(), audit: true,
		Summary: map[string]any{"user": u.Name, "user_uuid": u.UUID, "remote": remote, "step": step}})
}

// kindFactorReset is the kind of a reset of a user's second factor.
const kindFactorReset = "second_factor_reset"

// factorResetEvent is a reset of the second factor of the user u, as a
// line at warn that only a user with audit sees, as a failed sign-in is:
// an open alert until a person settles it or the user sets a factor up
// (AP SecondFactor, D94-C; logalerts.go). by says who reset it: the
// resetting user's name under "by" with the address it came from under
// "remote", or "via": "cli" for the server's command line.
func factorResetEvent(u store.User, by map[string]any) event {
	summary := map[string]any{"user": u.Name, "user_uuid": u.UUID}
	maps.Copy(summary, by)
	// the kind as a literal, which TestWrittenKindsAreListed reads
	return event{Kind: "second_factor_reset", Source: "server", Level: "warn", Time: time.Now(), audit: true, Summary: summary}
}

// logFactorReset writes the line of a reset of u's second factor by the
// signed-in user by, from the address remote.
func (s *Server) logFactorReset(u, by store.User, remote string) {
	ev := factorResetEvent(u, map[string]any{"by": by.Name, "remote": remote})
	ev.userID = by.ID
	s.logServer(ev)
}

// CommandLineFactorReset is the log's line of a reset of u's second
// factor made on the server's command line (massimo user totp <name>
// off), for the command to write into the store (D93-A).
func CommandLineFactorReset(u store.User) store.Event {
	return storedEvent(0, factorResetEvent(u, map[string]any{"via": "cli"}))
}

// logLockout writes locked_out at warn, as a line only a user with audit
// sees: an address locked out after too many failed logins or token
// checks (after), and for how long.
func (s *Server) logLockout(remote, after string) {
	s.logServer(event{Kind: "locked_out", Source: "server", Level: "warn", Time: time.Now(), audit: true,
		Summary: map[string]any{"remote": remote, "after": after, "for": s.authLockout.String()}})
}

// jsonString is a setting's JSON string, "" for anything else.
func jsonString(raw []byte) string {
	if len(raw) < 2 || raw[0] != '"' {
		return ""
	}
	var v string
	if err := json.Unmarshal(raw, &v); err != nil {
		return ""
	}
	return v
}
