// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The server's own backups (AP ServerBackup v1.0, Block 2, D11-A, D12-A,
// D13-A, D15-A; docs/store.md, "Server backups"; docs/api-v1.md, "Server
// backups"): the daily schedule in the box's local time, a run missed
// made five minutes after the start, the copies by what each target
// takes and each target's retention after them (internal/serverbackup,
// Catalogue), the retries of a failed backup or copy after 5 min, 30 min
// and 2 h, then a notification, a warning in the log and its alert; and
// the routes. Nothing is made while no key is set. One job runs at a
// time: the schedule's, a retry, or one asked for through the API.

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/serverbackup"
	"go.metaworx.ch/massimo/internal/store"
)

// serverBackupLate is how long after the start a run the schedule missed
// while the server was down is made.
const serverBackupLate = 5 * time.Minute

// serverBackupMinWait is the loop's shortest wait, so that a retry whose
// time is past and that a failure could not move on is not run again at
// once, over and over.
const serverBackupMinWait = time.Second

// maxServerBackupUpload bounds a server backup uploaded.
const maxServerBackupUpload = 8 << 30

// maxTargetName bounds a target's name, in bytes.
const maxTargetName = 64

// serverBackups is the state of the server's backups.
type serverBackups struct {
	// busy holds one job at a time; wake wakes the loop: a timer, a
	// setting changed, a key or a target added.
	busy chan struct{}
	wake chan struct{}
	// keyMu serialises the keys' changes, so that two of other kinds
	// cannot both pass the check of the kinds.
	keyMu sync.Mutex
	// armed counts the loop's timers set, for the tests, which move
	// the clock only once the loop waits.
	armed atomic.Int64
}

// newServerBackups makes the state.
func newServerBackups() serverBackups {
	return serverBackups{busy: make(chan struct{}, 1), wake: make(chan struct{}, 1)}
}

// wakeServerBackups wakes the loop, which reads the schedule again.
func (s *Server) wakeServerBackups() {
	select {
	case s.sb.wake <- struct{}{}:
	default:
	}
}

// sbClock is the schedule's clock: Options.serverBackupClock in the
// tests.
func (s *Server) sbClock() notify.Clock {
	if s.opts.serverBackupClock != nil {
		return s.opts.serverBackupClock
	}
	return realClock{}
}

// sbLocation is the box's time zone, whose time the schedule's is and
// whose days, weeks and months the targets count.
func (s *Server) sbLocation() *time.Location {
	if s.opts.serverBackupZone != nil {
		return s.opts.serverBackupZone
	}
	return time.Local
}

// catalogue is the catalogue's jobs over the store, with what serve was
// started with: its env file and its TLS files.
func (s *Server) catalogue() *serverbackup.Catalogue {
	var tls []serverbackup.TLSFile
	if s.opts.BackupTLSFiles != nil {
		tls = s.opts.BackupTLSFiles()
	}
	version := cmp.Or(s.opts.Update.Version, s.opts.Version)
	return &serverbackup.Catalogue{Store: s.opts.Store, EnvFile: s.opts.SettingsFile, TLSFiles: tls, Version: version, KeyInBackups: s.opts.KeyInBackups,
		Now: s.sbClock().Now, Location: s.sbLocation(), Log: s.partLog("serverbackup", nil), Failure: ServerBackupFailure}
}

// sbJob runs f as the one job, waiting for one that runs, of this
// server or of a command beside it (serverbackup.LockJobs); ctx ending
// first is an error.
func (s *Server) sbJob(ctx context.Context, f func() error) error {
	select {
	case s.sb.busy <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	defer func() { <-s.sb.busy }()
	unlock, err := serverbackup.LockJobs(ctx, s.opts.Store.Dir())
	if err != nil {
		return err
	}
	defer unlock()
	return f()
}

// scheduleTime reads the daily time, HH:MM; a setting that does not
// parse is the default, with a warning.
func (s *Server) scheduleTime(ctx context.Context) (hour, minute int) {
	v, err := s.opts.Store.SettingString(ctx, store.ServerBackupTimeKey)
	if err == nil && v != "" {
		if h, m, err := parseClock(v); err == nil {
			return h, m
		}
		s.log.Warn("server backups: the setting's time does not parse, the default applies", "key", store.ServerBackupTimeKey, "value", v)
	}
	h, m, _ := parseClock(store.DefaultServerBackupTime)
	return h, m
}

// parseClock reads HH:MM, 00:00 to 23:59.
func parseClock(v string) (hour, minute int, err error) {
	t, err := time.Parse("15:04", strings.TrimSpace(v))
	if err != nil || len(strings.TrimSpace(v)) != 5 {
		return 0, 0, fmt.Errorf("%q: want a time HH:MM, such as 03:30", v)
	}
	return t.Hour(), t.Minute(), nil
}

// slotAfter is the first run of the schedule after t, in loc: that day's
// time, or the next day's. A time a change to summer time skips is the
// hour after it (time.Date's normalisation); one a change back repeats
// is its first.
func slotAfter(t time.Time, hour, minute int, loc *time.Location) time.Time {
	l := t.In(loc)
	at := time.Date(l.Year(), l.Month(), l.Day(), hour, minute, 0, 0, loc)
	for !at.After(t) {
		l = l.AddDate(0, 0, 1)
		at = time.Date(l.Year(), l.Month(), l.Day(), hour, minute, 0, 0, loc)
	}
	return at
}

// slotBefore is the last run of the schedule at or before t.
func slotBefore(t time.Time, hour, minute int, loc *time.Location) time.Time {
	l := t.In(loc)
	at := time.Date(l.Year(), l.Month(), l.Day(), hour, minute, 0, 0, loc)
	if at.After(t) {
		l = l.AddDate(0, 0, -1)
		at = time.Date(l.Year(), l.Month(), l.Day(), hour, minute, 0, 0, loc)
	}
	return at
}

// missedRun reports whether the schedule missed its last run while the
// server was down: no scheduled backup with a copy there since it.
func (s *Server) missedRun(ctx context.Context, now time.Time) bool {
	h, m := s.scheduleTime(ctx)
	last := slotBefore(now, h, m, s.sbLocation())
	bs, err := s.opts.Store.ServerBackups(ctx)
	if err != nil {
		return false
	}
	for _, b := range bs {
		if b.Trigger == string(serverbackup.TriggerScheduled) && !b.Time.Before(last) &&
			slices.ContainsFunc(b.Copies, func(c store.ServerBackupCopy) bool { return c.State == store.CopyThere }) {
			return false
		}
	}
	return true
}

// nextRetry is the earliest retry due of a failed backup or copy, zero
// for none.
func (s *Server) nextRetry(ctx context.Context) time.Time {
	bs, err := s.opts.Store.ServerBackups(ctx)
	if err != nil {
		return time.Time{}
	}
	var next time.Time
	earlier := func(t time.Time) {
		if !t.IsZero() && (next.IsZero() || t.Before(next)) {
			next = t
		}
	}
	for _, b := range bs {
		if b.State == store.ServerBackupFailed {
			earlier(b.NextTry)
		}
		for _, c := range b.Copies {
			if c.State == store.CopyFailed {
				earlier(c.NextTry)
			}
		}
	}
	return next
}

// serverBackupLoop runs the schedule and the retries until ctx ends: a
// run missed while the server was down five minutes after the start,
// but with ServerBackupNoCatchUp, then the daily time, read again at
// each wake.
func (s *Server) serverBackupLoop(ctx context.Context) {
	st := s.opts.Store
	if st == nil || st.ReadOnly() {
		return
	}
	clock := s.sbClock()
	var late time.Time // a missed run's
	if start := clock.Now(); !s.opts.ServerBackupNoCatchUp && s.missedRun(ctx, start) {
		late = start.Add(serverBackupLate)
	}
	for {
		now := clock.Now()
		h, m := s.scheduleTime(ctx)
		due := slotAfter(now, h, m, s.sbLocation())
		if !late.IsZero() {
			due = late
		}
		next := due
		if r := s.nextRetry(ctx); !r.IsZero() && r.Before(next) {
			next = r
		}
		t := clock.AfterFunc(max(next.Sub(now), serverBackupMinWait), s.wakeServerBackups)
		s.sb.armed.Add(1)
		select {
		case <-ctx.Done():
			t.Stop()
			return
		case <-s.sb.wake:
		}
		t.Stop()
		now = clock.Now()
		if !now.Before(due) {
			late = time.Time{}
			s.scheduledBackup(ctx)
		}
		s.retryDue(ctx, now)
	}
}

// scheduledBackup makes the schedule's backup: a failed one of the
// schedule's before it gives way to it; without a key nothing is made.
func (s *Server) scheduledBackup(ctx context.Context) {
	err := s.sbJob(ctx, func() error {
		st := s.opts.Store
		if bs, err := st.ServerBackups(ctx); err == nil {
			for _, b := range bs {
				if b.State == store.ServerBackupFailed && b.Trigger == string(serverbackup.TriggerScheduled) {
					st.DeleteServerBackup(ctx, b.UUID)
				}
			}
		}
		_, outs, err := s.catalogue().Make(ctx, serverbackup.MakeRequest{Trigger: serverbackup.TriggerScheduled})
		s.reportServerBackup(outs, serverbackup.TriggerScheduled, 0)
		return err
	})
	switch {
	case errors.Is(err, serverbackup.ErrNoKey):
		s.log.Debug("server backups: no key; the schedule made nothing")
	case err != nil && ctx.Err() == nil:
		s.log.Debug("server backups: the scheduled backup failed", "error", err)
	}
}

// retryDue retries the failed backups and copies whose retry is due.
func (s *Server) retryDue(ctx context.Context, now time.Time) {
	bs, err := s.opts.Store.ServerBackups(ctx)
	if err != nil {
		return
	}
	for _, b := range bs {
		due := b.State == store.ServerBackupFailed && !b.NextTry.IsZero() && !now.Before(b.NextTry)
		for _, c := range b.Copies {
			due = due || c.State == store.CopyFailed && !c.NextTry.IsZero() && !now.Before(c.NextTry)
		}
		if !due || ctx.Err() != nil {
			continue
		}
		s.sbJob(ctx, func() error {
			_, outs, err := s.catalogue().RetryDue(ctx, b.UUID, now)
			s.reportServerBackup(outs, serverbackup.Trigger(b.Trigger), 0)
			return err
		})
	}
}

// shortID is a backup's uuid as a line names it: its last twelve hex
// digits, which a UUIDv7's random part makes its own.
func shortID(uuid string) string {
	if len(uuid) > 12 {
		return uuid[len(uuid)-12:]
	}
	return uuid
}

// reportServerBackup writes the steps of a job into the log, as the
// server's lines server_backup, by the user by: a backup made, copied,
// pruned, scanned or checked at info, a failure at info while a retry
// comes, else at warn, which is an alert until a later success on its
// target settles it (serverBackupSettles). A failure whose retries
// are spent is told too, to whoever holds backup.retry
// (notify.KindServerBackupFailed).
func (s *Server) reportServerBackup(outs []serverbackup.Outcome, trigger serverbackup.Trigger, by int64) {
	for _, o := range outs {
		sum := map[string]any{"step": o.Step}
		if o.Backup != "" {
			sum["backup"] = o.Backup
			sum["id"] = shortID(o.Backup)
		}
		if o.Target != "" {
			sum["target"] = o.Target
		}
		if o.Step == "make" {
			sum["trigger"] = string(trigger)
		}
		ev := systemEvent("server_backup", by, sum)
		switch {
		case o.Err != nil:
			sum["outcome"], sum["tries"] = "failed", o.Tries
			f := sbResult(o.Err)
			ev.Error, ev.Code, ev.Params = f.Error, f.Code, f.Params
			if !o.NextTry.IsZero() {
				sum["next_try"] = o.NextTry.UTC().Format(time.RFC3339)
			} else {
				ev.Level = "warn"
			}
		case o.Step == "prune" && o.Removed == 0:
			continue
		default:
			sum["outcome"] = "ok"
			if o.Step == "prune" {
				sum["removed"] = o.Removed
			}
			if o.Step == "scan" {
				sum["added"] = o.Added
			}
		}
		s.logServer(ev)
		if o.Err != nil && o.Spent {
			s.pushNotify(notify.Event{Kind: notify.KindServerBackupFailed, Values: map[string]any{"step": o.Step, "target": o.Target, "backup": o.Backup}})
		}
	}
}

// serverBackupSettles: a later success on the same target, which reaches
// it again, or a backup made, for a backup that failed; a check that
// found a copy changed, a later check on that target.
func serverBackupSettles(alert, later *event) bool {
	if summaryText(later, "outcome") != "ok" || summaryText(later, "target") != summaryText(alert, "target") {
		return false
	}
	switch step := summaryText(alert, "step"); step {
	case "check", "make":
		return summaryText(later, "step") == step
	}
	return true
}

// serverBackupRoutes registers the routes of the server's backups.
func (s *Server) serverBackupRoutes(api func(pattern, capability string, h func(http.ResponseWriter, *http.Request) error)) {
	api("GET /api/v1/server-backups", "backup.retry", s.listServerBackups)
	api("POST /api/v1/server-backups", "backup.server", s.makeServerBackup)
	api("POST /api/v1/server-backups/upload", "backup.server", s.uploadServerBackup)
	api("POST /api/v1/server-backups/key-file/settle", "backup.server", s.settleKeyFileRoute)
	api("PUT /api/v1/server-backups/{id}/pin", "backup.server", s.pinServerBackup)
	api("POST /api/v1/server-backups/{id}/check", "backup.server", s.checkServerBackup)
	api("GET /api/v1/server-backups/{id}/file", "backup.server", s.serverBackupFile)
	api("POST /api/v1/server-backups/{id}/retry", "backup.retry", s.retryServerBackup)
	api("DELETE /api/v1/server-backups/{id}", "backup.server", s.deleteServerBackup)
	api("PUT /api/v1/server-backups/{id}/copies/{target}", "backup.server", s.pushServerBackup)
	api("DELETE /api/v1/server-backups/{id}/copies/{target}", "backup.server", s.deleteServerBackupCopy)
	api("POST /api/v1/server-backups/{id}/copies/{target}/pull", "backup.server", s.pullServerBackup)
	api("GET /api/v1/server-backup-targets", "backup.server", s.listServerBackupTargets)
	api("GET /api/v1/server-backup-targets/kinds", "backup.server", s.serverBackupKinds)
	api("POST /api/v1/server-backup-targets", "backup.server", s.addServerBackupTarget)
	api("PUT /api/v1/server-backup-targets/{uuid}", "backup.server", s.putServerBackupTarget)
	api("DELETE /api/v1/server-backup-targets/{uuid}", "backup.server", s.deleteServerBackupTarget)
	api("POST /api/v1/server-backup-targets/{uuid}/test", "backup.server", s.testServerBackupTarget)
	api("GET /api/v1/server-backup-keys", "backup.server", s.listServerBackupKeys)
	// "owner" is capOwner, as a literal for the route tests' reading
	api("POST /api/v1/server-backup-keys", "owner", s.addServerBackupKey)
	api("POST /api/v1/server-backup-keys/{uuid}/confirm", "owner", s.confirmServerBackupKey)
	api("PUT /api/v1/server-backup-keys/{uuid}", "owner", s.putServerBackupKey)
	api("DELETE /api/v1/server-backup-keys/{uuid}", "owner", s.deleteServerBackupKey)
	api("POST /api/v1/server-backups/{id}/restore/plan", "owner", s.planServerRestore)
	api("POST /api/v1/server-backups/{id}/restore", "owner", s.restoreServerBackup)
	api("POST /api/v1/server-backups/{id}/check-key", "owner", s.checkServerBackupKey)
}

// sbFail maps an error of the catalogue to the refusal a page meets,
// its English text the error's own: a refusal as it is; one of sbCodes
// with its status and code, a copy the target keeps (ErrRetained, an
// S3 bucket's object lock) a conflict, not a target that failed, a
// copy's error with its params (sbOwnCode); any
// other a 502, server_backup_failed with its reason.
func sbFail(err error) error {
	var he *httpError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &he):
		return err
	}
	for _, m := range sbCodes {
		if errors.Is(err, m.sentinel) {
			he = m.code.refusal(m.status)
			he.msg = err.Error()
			if c, params := sbOwnCode(err, sbResults); c == m.code {
				// a copy's error names its file and its target
				he.params = params
			}
			return he
		}
	}
	return passed(http.StatusBadGateway, err, codeServerBackupFailed)
}

// sbStore is the store, or 503 without one, and with one opened
// read-only.
func (s *Server) sbStore() (*store.Store, error) {
	st, err := s.cubeStore()
	if err != nil {
		return nil, err
	}
	if st.ReadOnly() {
		return nil, refuse(http.StatusServiceUnavailable, codeServerBackupStoreReadOnly)
	}
	return st, nil
}

// timeOrNil is a time for an answer, nil for the zero time.
func timeOrNil(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	u := t.UTC()
	return &u
}

// serverBackupView is a backup as the API shows it.
type serverBackupView struct {
	UUID        string               `json:"uuid"`
	Time        time.Time            `json:"time"`
	Trigger     string               `json:"trigger"`
	By          string               `json:"by,omitempty"`
	State       string               `json:"state"`
	Size        int64                `json:"size"`
	SHA256      string               `json:"sha256,omitempty"`
	Label       string               `json:"label,omitempty"`
	Version     string               `json:"version,omitempty"`
	Node        string               `json:"node,omitempty"`
	ThisBox     bool                 `json:"this_box"`
	Manifest    json.RawMessage      `json:"manifest,omitempty"`
	PinnedUntil *time.Time           `json:"pinned_until"`
	Error       string               `json:"error,omitempty"`
	Code        string               `json:"code,omitempty"`
	Params      map[string]any       `json:"params,omitempty"`
	Tries       int                  `json:"tries"`
	NextTry     *time.Time           `json:"next_try"`
	Copies      []serverBackupCopyAt `json:"copies"`
}

// serverBackupCopyAt is a backup's copy on a target, as the API shows it.
type serverBackupCopyAt struct {
	Target     string     `json:"target"`
	TargetName string     `json:"target_name"`
	Path       string     `json:"path,omitempty"`
	FullPath   string     `json:"full_path,omitempty"`
	State      string     `json:"state"`
	Pulled     bool       `json:"pulled"`
	PushedAt   *time.Time `json:"pushed_at"`
	CheckedAt  *time.Time `json:"checked_at"`
	// Error is the copy's, in English; Code and Params its code and the
	// values its text names, where it has them, as the backup's.
	Error   string         `json:"error,omitempty"`
	Code    string         `json:"code,omitempty"`
	Params  map[string]any `json:"params,omitempty"`
	Tries   int            `json:"tries"`
	NextTry *time.Time     `json:"next_try"`
}

// viewServerBackup is a backup as the API shows it, its copies at their
// places (placesOf).
func (s *Server) viewServerBackup(ctx context.Context, b store.ServerBackup, at copyPlaces) serverBackupView {
	v := serverBackupView{UUID: b.UUID, Time: b.Time.UTC(), Trigger: b.Trigger, State: b.State, Size: b.Size, SHA256: b.SHA256,
		Manifest: b.Manifest, PinnedUntil: timeOrNil(b.PinnedUntil), Error: b.Error, Code: b.ErrorCode, Params: b.ErrorParams,
		Tries: b.Tries, NextTry: timeOrNil(b.NextTry), Copies: []serverBackupCopyAt{}}
	if b.UserID != 0 {
		if u, ok, err := s.opts.Store.UserByID(ctx, b.UserID); err == nil && ok {
			v.By = u.Name
		}
	}
	if len(b.Manifest) > 0 {
		if m, sig, err := serverbackup.ParseManifest(serverbackup.Raw{Manifest: b.Manifest, Signature: []byte(b.Signature)}); err == nil {
			v.Label, v.Version, v.Node = m.Label, m.Version, m.Node.Fingerprint
			v.ThisBox = sig.Verdict(s.opts.Store.NodeKeys()...) == serverbackup.ThisBox
		}
	}
	if !at.full {
		v.Error, v.Params = withoutDirs(v.Error), paramsWithoutDirs(v.Params)
	}
	for _, c := range b.Copies {
		cv := serverBackupCopyAt{Target: c.TargetUUID, TargetName: at.names[c.TargetUUID], Path: c.Path, State: c.State, Pulled: c.Pulled,
			PushedAt: timeOrNil(c.PushedAt), CheckedAt: timeOrNil(c.CheckedAt), Error: c.Error, Code: c.ErrorCode, Params: c.ErrorParams,
			Tries: c.Tries, NextTry: timeOrNil(c.NextTry)}
		if t, ok := at.local[c.TargetUUID]; ok {
			if !at.full {
				cv.Error, cv.Params = withoutDirs(cv.Error), paramsWithoutDirs(cv.Params)
			} else if c.Path != "" {
				cv.FullPath, _ = at.cat.LocalFile(t, c.Path)
			}
		}
		v.Copies = append(v.Copies, cv)
	}
	return v
}

// copyPlaces are what a backup's copies are shown with: the targets'
// names by uuid; the local targets by uuid; whether the reader holds
// backup.server, who sees the targets' fields (full), and then the
// catalogue that opens the local targets, whose copies show their full
// paths on this box. To any other reader neither a local copy's error
// nor the backup's or a job step's names a directory, in its text
// (withoutDirs) or its params (paramsWithoutDirs).
type copyPlaces struct {
	names map[string]string
	local map[string]store.ServerBackupTarget
	full  bool
	cat   *serverbackup.Catalogue
}

// placesOf are the copies' places for who asks (r).
func (s *Server) placesOf(r *http.Request, ts []store.ServerBackupTarget) copyPlaces {
	at := copyPlaces{names: map[string]string{}, local: map[string]store.ServerBackupTarget{}, full: principalOf(r).has("backup.server")}
	for _, t := range ts {
		at.names[t.UUID] = t.Name
		if t.Kind == serverbackup.KindLocal {
			at.local[t.UUID] = t
		}
	}
	if at.full && len(at.local) > 0 {
		at.cat = s.catalogue()
	}
	return at
}

// dirsInText are the directories of the absolute paths in an error's
// text: after its start, a space, a quote, a parenthesis or "=", a
// slash or a backslash, on Windows after a drive letter, then what runs
// to the path's last separator; a URL's path, after its host, is none.
var dirsInText = regexp.MustCompile(`(^|[\s"'(=])((?:[A-Za-z]:)?[/\\][^\s:"']*[/\\])`)

// withoutDirs is an error's text with each absolute path cut to its last
// element, "…/massimo-….zip", for a reader who does not see the targets'
// fields: a local target's error names the box's directories, the data
// directory among them.
func withoutDirs(msg string) string {
	return dirsInText.ReplaceAllString(msg, "${1}…/")
}

// targetState is a target as the list of backups shows it: its state,
// without its fields.
type targetState struct {
	UUID        string     `json:"uuid"`
	Name        string     `json:"name"`
	Kind        string     `json:"kind"`
	Takes       string     `json:"takes"`
	Enabled     bool       `json:"enabled"`
	LastSuccess *time.Time `json:"last_success"`
	Behind      bool       `json:"behind"`
}

// targetStates are the targets' states: each one's last copy put there,
// and whether it is two periods behind.
func (s *Server) targetStates(ts []store.ServerBackupTarget, bs []store.ServerBackup, now time.Time) []targetState {
	out := []targetState{}
	for _, t := range ts {
		var last time.Time
		for _, b := range bs {
			if c, ok := b.Copy(t.UUID); ok && c.State == store.CopyThere && c.PushedAt.After(last) {
				last = c.PushedAt
			}
		}
		out = append(out, targetState{UUID: t.UUID, Name: t.Name, Kind: t.Kind, Takes: t.Takes, Enabled: t.Enabled, LastSuccess: timeOrNil(last),
			Behind: t.Enabled && serverbackup.Takes(t.Takes).Behind(last, t.CreatedAt, now)})
	}
	return out
}

// listServerBackups handles GET /api/v1/server-backups: the backups with
// their copies, newest first, a local copy's full path for a holder of
// backup.server, each target's state, whether a key is set, the daily
// time and the next run.
func (s *Server) listServerBackups(w http.ResponseWriter, r *http.Request) error {
	st, err := s.cubeStore()
	if err != nil {
		return err
	}
	ctx := r.Context()
	bs, err := st.ServerBackups(ctx)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	ts, err := st.ServerBackupTargets(ctx)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	keys, err := st.ServerBackupKeys(ctx)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	at := s.placesOf(r, ts)
	out := []serverBackupView{}
	for _, b := range bs {
		out = append(out, s.viewServerBackup(ctx, b, at))
	}
	confirmed := 0
	for _, k := range keys {
		if !k.Pending {
			confirmed++
		}
	}
	now := s.sbClock().Now()
	h, m := s.scheduleTime(ctx)
	writeJSON(w, http.StatusOK, map[string]any{
		"backups": out, "targets": s.targetStates(ts, bs, now), "keys": confirmed, "key_file": s.keyFileState(ctx),
		"time": fmt.Sprintf("%02d:%02d", h, m), "next_run": slotAfter(now, h, m, s.sbLocation()).UTC(),
	})
	return nil
}

// outcomeView is a step of a job as an answer names it.
type outcomeView struct {
	Step   string `json:"step"`
	Target string `json:"target,omitempty"`
	OK     bool   `json:"ok"`
	// Error is why a step failed, in English; Code and Params its code
	// and the values its text names, where it has them (sbResult).
	Error   string         `json:"error,omitempty"`
	Code    string         `json:"code,omitempty"`
	Params  map[string]any `json:"params,omitempty"`
	Removed int            `json:"removed,omitempty"`
	Added   int            `json:"added,omitempty"`
}

// outcomeViews are a job's steps as an answer names them, at the
// copies' places (placesOf): the backup's own step's error, and a local
// target's, without their directories for a reader who does not hold
// backup.server.
func outcomeViews(outs []serverbackup.Outcome, at copyPlaces) []outcomeView {
	v := []outcomeView{}
	for _, o := range outs {
		ov := outcomeView{Step: o.Step, Target: o.Target, OK: o.Err == nil, Removed: o.Removed, Added: o.Added}
		if o.Err != nil {
			f := sbResult(o.Err)
			ov.Error, ov.Code, ov.Params = f.Error, f.Code, f.Params
			if _, local := at.local[o.TargetUUID]; !at.full && (local || o.TargetUUID == "") {
				ov.Error, ov.Params = withoutDirs(ov.Error), paramsWithoutDirs(ov.Params)
			}
		}
		v = append(v, ov)
	}
	return v
}

// answerBackup writes a backup and the steps that made it.
func (s *Server) answerBackup(w http.ResponseWriter, r *http.Request, status int, b store.ServerBackup, outs []serverbackup.Outcome) error {
	ts, err := s.opts.Store.ServerBackupTargets(r.Context())
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	at := s.placesOf(r, ts)
	writeJSON(w, status, map[string]any{"backup": s.viewServerBackup(r.Context(), b, at), "steps": outcomeViews(outs, at)})
	return nil
}

// decodeBody reads a JSON body into v; an empty body leaves v as it is.
// A field the route does not know is refused.
func decodeBody(r *http.Request, v any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil && !errors.Is(err, io.EOF) {
		return fail(http.StatusBadRequest, "bad body: %v", err)
	}
	return nil
}

// makeServerBackup handles POST /api/v1/server-backups: a backup now,
// {"label", "target"}, the target a uuid or a name; without one, to the
// targets that take it.
func (s *Server) makeServerBackup(w http.ResponseWriter, r *http.Request) error {
	if _, err := s.sbStore(); err != nil {
		return err
	}
	var req struct {
		Label  string `json:"label"`
		Target string `json:"target"`
	}
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	if err := serverbackup.CheckLabel(req.Label); err != nil {
		return fail(http.StatusBadRequest, "%v", err)
	}
	by := principalOf(r).userID()
	var b store.ServerBackup
	var outs []serverbackup.Outcome
	err := s.sbJob(r.Context(), func() error {
		var err error
		b, outs, err = s.catalogue().Make(r.Context(), serverbackup.MakeRequest{Trigger: serverbackup.TriggerManual, UserID: by, Label: req.Label, Target: req.Target})
		s.reportServerBackup(outs, serverbackup.TriggerManual, by)
		return err
	})
	if err != nil {
		return sbFail(err)
	}
	auditTarget(r, "serverbackup:"+b.UUID)
	return s.answerBackup(w, r, http.StatusCreated, b, outs)
}

// uploadServerBackup handles POST /api/v1/server-backups/upload: a
// backup file from elsewhere, the body, to the local target, where it
// stays until it is deleted. Its body is not read ahead for the audit
// (streamedBodies).
func (s *Server) uploadServerBackup(w http.ResponseWriter, r *http.Request) error {
	st, err := s.sbStore()
	if err != nil {
		return err
	}
	// A backup uploaded waits to be restored with its users: asked before
	// the body is kept (AP KeyLife v1.3, Block 10). A refused body is read
	// to its end first, within the upload's limit, as the server would
	// otherwise close the connection on a large one before the browser
	// reads the refusal, and the page could not ask.
	askedBy, err := s.asksBy(r, askGive)
	if err != nil {
		io.Copy(io.Discard, http.MaxBytesReader(w, r.Body, maxServerBackupUpload))
		return err
	}
	tmp, err := os.MkdirTemp(st.Dir(), ".serverbackup-upload-*")
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	defer os.RemoveAll(tmp)
	path := filepath.Join(tmp, "upload.zip")
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	_, err = io.Copy(f, http.MaxBytesReader(w, r.Body, maxServerBackupUpload))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		return refuse(http.StatusRequestEntityTooLarge, codeServerBackupTooLarge, int64(maxServerBackupUpload))
	case err != nil:
		return fail(http.StatusBadRequest, "the upload: %v", err)
	}
	// The file may have taken long: whoever sent it is asked again before
	// it is kept, and the password the ask took must still be theirs.
	p, ok := s.admit(w, r, "POST /api/v1/server-backups/upload", "backup.server", routeUnscoped)
	if !ok {
		return nil
	}
	if askedBy != nil {
		stands, err := s.opts.Store.PasswordStands(r.Context(), p.user.ID, *askedBy)
		if err != nil {
			return fail(http.StatusInternalServerError, "%v", err)
		}
		if !stands {
			return s.passwordNeeded(r.Context(), p.user)
		}
	}
	by := principalOf(r).userID()
	var b store.ServerBackup
	var o serverbackup.Outcome
	err = s.sbJob(r.Context(), func() error {
		var err error
		b, o, err = s.catalogue().Upload(r.Context(), path, by)
		if o.Step != "" {
			s.reportServerBackup([]serverbackup.Outcome{o}, "", by)
		}
		return err
	})
	if err != nil {
		return sbFail(err)
	}
	auditTarget(r, "serverbackup:"+b.UUID)
	return s.answerBackup(w, r, http.StatusCreated, b, []serverbackup.Outcome{o})
}

// pinServerBackup handles PUT /api/v1/server-backups/{id}/pin:
// {"pinned": true} keeps it from every retention until it is unpinned,
// with "until" until then; {"pinned": false} unpins it.
func (s *Server) pinServerBackup(w http.ResponseWriter, r *http.Request) error {
	st, err := s.sbStore()
	if err != nil {
		return err
	}
	var req struct {
		Pinned *bool      `json:"pinned"`
		Until  *time.Time `json:"until"`
	}
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	if req.Pinned == nil {
		return fail(http.StatusBadRequest, `want {"pinned": true} or {"pinned": false}`)
	}
	until := time.Time{}
	if *req.Pinned {
		until = serverbackup.PinForever
		if req.Until != nil {
			if !req.Until.After(s.sbClock().Now()) {
				return fail(http.StatusBadRequest, "until lies in the past")
			}
			until = *req.Until
		}
	}
	id := r.PathValue("id")
	if b, ok, _ := st.ServerBackup(r.Context(), id); ok {
		auditChange(r, "pinned_until", timeOrNil(b.PinnedUntil), timeOrNil(until))
	}
	if err := st.PinServerBackup(r.Context(), id, until); err != nil {
		return sbFail(err)
	}
	b, _, err := st.ServerBackup(r.Context(), id)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	return s.answerBackup(w, r, http.StatusOK, b, nil)
}

// checkServerBackup handles POST /api/v1/server-backups/{id}/check: its
// copies read back, each whole, for their size and hash, without the
// key; {"target"} the one on that target alone.
func (s *Server) checkServerBackup(w http.ResponseWriter, r *http.Request) error {
	if _, err := s.sbStore(); err != nil {
		return err
	}
	var req struct {
		Target string `json:"target"`
	}
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	by := principalOf(r).userID()
	var b store.ServerBackup
	var outs []serverbackup.Outcome
	err := s.sbJob(r.Context(), func() error {
		var err error
		b, outs, err = s.catalogue().Check(r.Context(), r.PathValue("id"), req.Target)
		s.reportServerBackup(outs, "", by)
		return err
	})
	if err != nil {
		return sbFail(err)
	}
	return s.answerBackup(w, r, http.StatusOK, b, outs)
}

// serverBackupFile handles GET /api/v1/server-backups/{id}/file: the
// file, from a target that holds it, the local ones first, by ranges.
// A request that may get the file's first byte (fromStart) gets a copy
// checked against the catalogue (OpenCopy), as a new box restoring it
// has no hash to check it with; one range that starts later, a
// download resumed, is not checked again.
func (s *Server) serverBackupFile(w http.ResponseWriter, r *http.Request) error {
	st, err := s.cubeStore()
	if err != nil {
		return err
	}
	b, ok, err := st.ServerBackup(r.Context(), r.PathValue("id"))
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	if !ok {
		return refuse(http.StatusNotFound, codeServerBackupUnknown, r.PathValue("id"))
	}
	open := s.catalogue().OpenDownload
	if fromStart(r.Header.Get("Range"), r.Header.Get("If-Range")) {
		open = s.catalogue().OpenCopy
	}
	f, size, name, err := open(r.Context(), b.UUID)
	if err != nil {
		return sbFail(err)
	}
	defer f.Close()
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	http.ServeContent(w, r, name, b.Time, io.NewSectionReader(f, 0, size))
	return nil
}

// fromStart reports whether a request, by its Range header, rng, and its
// If-Range, ifRange, may get the file's first byte: all but a request
// of one byte range with an explicit start above 0 and without If-Range
// (whose mismatch sends the whole file). A suffix range may reach the
// start, and ranges of several may too: http.ServeContent sends the
// whole file where their sizes sum to more than it.
func fromStart(rng, ifRange string) bool {
	spec, ok := strings.CutPrefix(strings.TrimSpace(rng), "bytes=")
	if !ok || ifRange != "" || strings.Contains(spec, ",") {
		return true
	}
	start, _, _ := strings.Cut(strings.TrimSpace(spec), "-")
	return start == "" || strings.Trim(start, "0123456789") != "" || strings.TrimLeft(start, "0") == ""
}

// retryServerBackup handles POST /api/v1/server-backups/{id}/retry: a
// failed backup made again as the schedule made it, or a backup's failed
// copies made again, each target pruned after as the schedule would
// (D13-A).
func (s *Server) retryServerBackup(w http.ResponseWriter, r *http.Request) error {
	st, err := s.sbStore()
	if err != nil {
		return err
	}
	id := r.PathValue("id")
	b, ok, err := st.ServerBackup(r.Context(), id)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	if !ok {
		return refuse(http.StatusNotFound, codeServerBackupUnknown, id)
	}
	if b.State != store.ServerBackupFailed && !slices.ContainsFunc(b.Copies, func(c store.ServerBackupCopy) bool { return c.State == store.CopyFailed }) {
		return refuseSaying(http.StatusConflict, fmt.Sprintf("the backup %s has nothing that failed to retry", id), codeServerBackupNothingToRetry)
	}
	// A failed copy on a local target, with no copy on a local target
	// there to put again, comes from another target, as a pull brings it,
	// to be restored with its users: asked (AP KeyLife v1.3, Block 10); a
	// copy put from one already on the box, a copy to another target and a
	// backup made again are not. A target not read counts as local.
	failedLocal, thereLocal := false, false
	for _, cp := range b.Copies {
		t, ok, err := st.ServerBackupTarget(r.Context(), cp.TargetUUID)
		local := err != nil || ok && t.Kind == serverbackup.KindLocal
		switch {
		case local && cp.State == store.CopyFailed:
			failedLocal = true
		case local && cp.State == store.CopyThere && err == nil:
			thereLocal = true
		}
	}
	if failedLocal && !thereLocal {
		if err := s.asks(r, askGive); err != nil {
			return err
		}
	}
	by := principalOf(r).userID()
	var outs []serverbackup.Outcome
	err = s.sbJob(r.Context(), func() error {
		var err error
		b, outs, err = s.catalogue().Retry(r.Context(), id)
		s.reportServerBackup(outs, serverbackup.Trigger(b.Trigger), by)
		return err
	})
	if err != nil {
		return sbFail(err)
	}
	s.wakeServerBackups()
	return s.answerBackup(w, r, http.StatusOK, b, outs)
}

// deleteServerBackup handles DELETE /api/v1/server-backups/{id}: a
// backup of which no target holds a copy goes from the catalogue, one
// that failed, or whose copies a stop broke off; one with a copy there
// is refused, its copies deleted first.
func (s *Server) deleteServerBackup(w http.ResponseWriter, r *http.Request) error {
	if _, err := s.sbStore(); err != nil {
		return err
	}
	err := s.sbJob(r.Context(), func() error {
		return s.catalogue().Delete(r.Context(), r.PathValue("id"))
	})
	if err != nil {
		return sbFail(err)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// pushServerBackup handles PUT /api/v1/server-backups/{id}/copies/{target}:
// a copy put on the target, a uuid or a name, from one that is there.
func (s *Server) pushServerBackup(w http.ResponseWriter, r *http.Request) error {
	return s.copyServerBackup(w, r, false)
}

// pullServerBackup handles POST …/copies/{target}/pull: the copy on the
// target fetched to the local target, where it stays until it is deleted.
func (s *Server) pullServerBackup(w http.ResponseWriter, r *http.Request) error {
	return s.copyServerBackup(w, r, true)
}

// copyServerBackup is a push or a pull.
func (s *Server) copyServerBackup(w http.ResponseWriter, r *http.Request, pull bool) error {
	if _, err := s.sbStore(); err != nil {
		return err
	}
	if pull {
		// A backup pulled waits to be restored with its users (AP KeyLife
		// v1.3, Block 10); a push sends one away, unasked.
		if err := s.asks(r, askGive); err != nil {
			return err
		}
	}
	by := principalOf(r).userID()
	var b store.ServerBackup
	var o serverbackup.Outcome
	err := s.sbJob(r.Context(), func() error {
		var err error
		c := s.catalogue()
		if pull {
			b, o, err = c.Pull(r.Context(), r.PathValue("id"), r.PathValue("target"))
		} else {
			b, o, err = c.Push(r.Context(), r.PathValue("id"), r.PathValue("target"))
		}
		if o.Step != "" {
			s.reportServerBackup([]serverbackup.Outcome{o}, "", by)
		}
		return err
	})
	if err != nil {
		return sbFail(err)
	}
	return s.answerBackup(w, r, http.StatusOK, b, []serverbackup.Outcome{o})
}

// deleteServerBackupCopy handles DELETE …/copies/{target}: the copy's
// file removed from the target, and the backup from the catalogue with
// its last copy.
func (s *Server) deleteServerBackupCopy(w http.ResponseWriter, r *http.Request) error {
	if _, err := s.sbStore(); err != nil {
		return err
	}
	err := s.sbJob(r.Context(), func() error {
		return s.catalogue().DeleteCopy(r.Context(), r.PathValue("id"), r.PathValue("target"))
	})
	if err != nil {
		return sbFail(err)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// targetView is a target as the API shows it: its fields, never its
// secret, whether it has one; of a secret the server made, its public
// part (an SFTP target's key line, for authorized_keys).
type targetView struct {
	targetState
	Config     map[string]string   `json:"config"`
	HasSecret  bool                `json:"has_secret"`
	SecretLost bool                `json:"secret_lost,omitempty"`
	PublicKey  string              `json:"public_key,omitempty"`
	Retention  serverbackup.Policy `json:"retention"`
	CreatedAt  time.Time           `json:"created_at"`
	UpdatedAt  time.Time           `json:"updated_at"`
}

// viewTarget is a target as the API shows it.
func viewTarget(t store.ServerBackupTarget, state targetState) targetView {
	var p serverbackup.Policy
	json.Unmarshal(t.Retention, &p)
	v := targetView{targetState: state, Config: t.Config, HasSecret: t.Secret != "" || t.SecretLost, SecretLost: t.SecretLost,
		Retention: p, CreatedAt: t.CreatedAt.UTC(), UpdatedAt: t.UpdatedAt.UTC()}
	if k, ok := serverbackup.KindOf(t.Kind); ok && k.Public != nil && t.Secret != "" {
		v.PublicKey, _ = k.Public(t.Secret)
	}
	return v
}

// listServerBackupTargets handles GET /api/v1/server-backup-targets.
func (s *Server) listServerBackupTargets(w http.ResponseWriter, r *http.Request) error {
	st, err := s.cubeStore()
	if err != nil {
		return err
	}
	ts, err := st.ServerBackupTargets(r.Context())
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	bs, err := st.ServerBackups(r.Context())
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	states := s.targetStates(ts, bs, s.sbClock().Now())
	out := []targetView{}
	for i, t := range ts {
		out = append(out, viewTarget(t, states[i]))
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

// kindView is a kind of target as GET …/kinds shows it; MakesSecret
// says that the server makes its secret, which nobody enters (an SFTP
// target's key), so that a new box cannot read from it (newbox.go).
type kindView struct {
	Name        string      `json:"name"`
	Secret      string      `json:"secret,omitempty"`
	MakesSecret bool        `json:"makes_secret,omitempty"`
	Fields      []fieldView `json:"fields"`
}

// fieldView is one field of a kind's form; its text is
// serverbackup.field.<kind>.<key> in the web UI's languages, and that
// of its warning, for a value Warn matches, serverbackup.warn.<kind>.<key>.
// Where says how it tells where the kind's secret goes (url, value or
// domain, serverbackup.Field.Where), so that the card asks for the
// secret again where the server would.
type fieldView struct {
	Key      string   `json:"key"`
	Type     string   `json:"type"`
	Required bool     `json:"required"`
	Default  string   `json:"default,omitempty"`
	Choices  []string `json:"choices,omitempty"`
	Warn     string   `json:"warn,omitempty"`
	Where    string   `json:"where,omitempty"`
}

// serverBackupKinds handles GET /api/v1/server-backup-targets/kinds: the
// kinds of target this server knows and their fields, which the card's
// form is drawn from.
func (s *Server) serverBackupKinds(w http.ResponseWriter, r *http.Request) error {
	out := []kindView{}
	for _, k := range serverbackup.Kinds() {
		kv := kindView{Name: k.Name, MakesSecret: k.MakeSecret != nil, Fields: []fieldView{}}
		if f, ok := k.Secret(); ok {
			kv.Secret = f.Key
		}
		for _, f := range k.Fields {
			kv.Fields = append(kv.Fields, fieldView{Key: f.Key, Type: f.Type, Required: f.Required, Default: f.Default, Choices: f.Choices, Warn: f.Warn, Where: f.Where})
		}
		out = append(out, kv)
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

// targetRequest is the body of a target added or changed: a field left
// out stays as it is (a new target's defaults).
type targetRequest struct {
	Name      *string              `json:"name"`
	Kind      string               `json:"kind"`
	Config    map[string]string    `json:"config"`
	Secret    *string              `json:"secret"`
	Takes     *string              `json:"takes"`
	Retention *serverbackup.Policy `json:"retention"`
	Enabled   *bool                `json:"enabled"`
}

// apply checks the request and writes it into t, a target of kind k.
// Of a kind with a secret field, a change to the config that would send
// the secret elsewhere and keeps it is refused (D26-A): the fields the
// kind marks say where it goes (a WebDAV URL's scheme, host and port, a
// Nextcloud server's; an SMB host, port and domain), so that one who may
// change a target but never sees its secret could otherwise send it to
// a server of their own. The secret comes again with such a change; a
// new folder, name, retention or schedule keeps it, and so does any
// change of a kind whose secret stays on the box (S3's).
func (req targetRequest) apply(k serverbackup.Kind, t *store.ServerBackupTarget) error {
	before := t.Config
	if req.Name != nil {
		t.Name = strings.TrimSpace(*req.Name)
	}
	if t.Name == "" || len(t.Name) > maxTargetName || strings.ContainsFunc(t.Name, func(r rune) bool { return r < 0x20 || r == 0x7f }) {
		return refuse(http.StatusBadRequest, codeBackupTargetNameBad, maxTargetName)
	}
	if req.Secret != nil {
		_, field := k.Secret()
		switch {
		case k.MakeSecret != nil && *req.Secret != "":
			return fail(http.StatusBadRequest, `a target of kind %s takes no secret: the server makes its key, and "secret": "" a new one`, k.Name)
		case !field && *req.Secret != "":
			return fail(http.StatusBadRequest, "a target of kind %s takes no secret", k.Name)
		}
		t.Secret, t.SecretLost = *req.Secret, false
	}
	if k.MakeSecret != nil && t.Secret == "" && !t.SecretLost {
		secret, err := k.MakeSecret()
		if err != nil {
			return fail(http.StatusInternalServerError, "%v", err)
		}
		t.Secret = secret
	}
	if req.Config != nil {
		t.Config = req.Config
	}
	cfg, err := k.Check(t.Config, t.Secret != "" || t.SecretLost)
	if err != nil {
		return passed(http.StatusBadRequest, err, codeBackupTargetSettingsBad)
	}
	if f, ok := k.Secret(); ok && req.Secret == nil && t.Secret != "" {
		if moved := k.SecretMovedBy(before, cfg); len(moved) > 0 {
			return refuseSaying(http.StatusBadRequest, fmt.Sprintf(`a change to %s sends a %s target's %s elsewhere: send it again, in "secret", with the change`,
				strings.Join(moved, ", "), k.Name, f.Key), codeBackupTargetSecretAgain)
		}
	}
	t.Config = cfg
	if req.Takes != nil {
		if !serverbackup.Takes(*req.Takes).Valid() {
			return fail(http.StatusBadRequest, "takes %q: want every, daily, weekly or monthly", *req.Takes)
		}
		t.Takes = *req.Takes
	}
	if req.Retention != nil {
		if err := req.Retention.Check(); err != nil {
			return fail(http.StatusBadRequest, "%v", err)
		}
		t.Retention, _ = json.Marshal(*req.Retention)
	}
	if req.Enabled != nil {
		t.Enabled = *req.Enabled
	}
	return nil
}

// answerTarget writes a target with its state.
func (s *Server) answerTarget(w http.ResponseWriter, r *http.Request, status int, t store.ServerBackupTarget, extra map[string]any) error {
	bs, err := s.opts.Store.ServerBackups(r.Context())
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	out := map[string]any{"target": viewTarget(t, s.targetStates([]store.ServerBackupTarget{t}, bs, s.sbClock().Now())[0])}
	for k, v := range extra {
		out[k] = v
	}
	writeJSON(w, status, out)
	return nil
}

// addServerBackupTarget handles POST /api/v1/server-backup-targets: a
// target of a kind with its fields, its secret, what it takes and its
// retention (serverbackup.DefaultPolicy where left out); it is scanned
// at once for the backups it holds.
func (s *Server) addServerBackupTarget(w http.ResponseWriter, r *http.Request) error {
	st, err := s.sbStore()
	if err != nil {
		return err
	}
	var req targetRequest
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	k, ok := serverbackup.KindOf(req.Kind)
	if !ok {
		var names []string
		for _, k := range serverbackup.Kinds() {
			names = append(names, k.Name)
		}
		return fail(http.StatusBadRequest, "kind %q: want one of %s", req.Kind, strings.Join(names, ", "))
	}
	def, _ := json.Marshal(serverbackup.DefaultPolicy)
	t := store.ServerBackupTarget{Kind: k.Name, Takes: string(serverbackup.TakesEvery), Retention: def, Enabled: true}
	if err := req.apply(k, &t); err != nil {
		return err
	}
	t, err = st.AddServerBackupTarget(r.Context(), t, principalOf(r).userID())
	if err != nil {
		return sbFail(err)
	}
	auditTarget(r, "serverbackup-target:"+t.UUID)
	s.keyFileConfigured(r.Context())
	extra := map[string]any{}
	s.sbJob(r.Context(), func() error {
		added, skipped, err := s.catalogue().ScanTarget(r.Context(), t)
		s.reportServerBackup([]serverbackup.Outcome{{Step: "scan", Target: t.Name, TargetUUID: t.UUID, Added: added, Err: err}}, "", principalOf(r).userID())
		extra["found"] = added
		if err != nil {
			extra["scan_error"] = err.Error()
			sbBeside(extra, "scan_error", err)
			hostKeyAnswer(err, extra)
		}
		var names []string
		for _, sk := range skipped {
			names = append(names, sk.Name)
		}
		if len(names) > 0 {
			extra["skipped"] = names
		}
		return err
	})
	s.wakeServerBackups()
	return s.answerTarget(w, r, http.StatusCreated, t, extra)
}

// putServerBackupTarget handles PUT …/server-backup-targets/{uuid}: the
// fields given changed, the others kept; "secret" replaces the secret,
// "" removes it, left out keeps it. Of a kind that makes its secret (an
// SFTP target's key), "" makes a new one, and no other is taken.
func (s *Server) putServerBackupTarget(w http.ResponseWriter, r *http.Request) error {
	st, err := s.sbStore()
	if err != nil {
		return err
	}
	var req targetRequest
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	cur, ok, err := st.ServerBackupTarget(r.Context(), r.PathValue("uuid"))
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	if !ok {
		return refuse(http.StatusNotFound, codeBackupTargetUnknown, r.PathValue("uuid"))
	}
	if req.Kind != "" && req.Kind != cur.Kind {
		return fail(http.StatusBadRequest, "a target's kind does not change; add a target of kind %s", req.Kind)
	}
	k, ok := serverbackup.KindOf(cur.Kind)
	if !ok {
		return refuse(http.StatusConflict, codeBackupTargetKindUnknown, cur.Kind)
	}
	t, err := st.UpdateServerBackupTarget(r.Context(), cur.UUID, func(t *store.ServerBackupTarget) error { return req.apply(k, t) }, principalOf(r).userID())
	if err != nil {
		return sbFail(err)
	}
	auditChange(r, "target", cur.Name, t.Name)
	s.wakeServerBackups()
	return s.answerTarget(w, r, http.StatusOK, t, nil)
}

// deleteServerBackupTarget handles DELETE …/server-backup-targets/{uuid}:
// the target and its copies go from the catalogue; its files stay.
func (s *Server) deleteServerBackupTarget(w http.ResponseWriter, r *http.Request) error {
	st, err := s.sbStore()
	if err != nil {
		return err
	}
	if err := st.DeleteServerBackupTarget(r.Context(), r.PathValue("uuid")); err != nil {
		return sbFail(err)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// hostKeyAnswer adds to an answer the host key an SFTP target's error
// names: host_key, the host's, to confirm as the target's host_key, and
// pinned_host_key, the one confirmed, where the host's changed.
func hostKeyAnswer(err error, out map[string]any) {
	var hk *serverbackup.HostKeyError
	if !errors.As(err, &hk) {
		return
	}
	out["host_key"] = hk.Fingerprint
	if hk.Pinned != "" {
		out["pinned_host_key"] = hk.Pinned
	}
}

// testServerBackupTarget handles POST …/server-backup-targets/{uuid}/test:
// the target reached and written to, its outcome the answer's "ok" and
// "error", with its code and params where it has them (sbResult), and an
// SFTP host's key to confirm (hostKeyAnswer).
func (s *Server) testServerBackupTarget(w http.ResponseWriter, r *http.Request) error {
	st, err := s.cubeStore()
	if err != nil {
		return err
	}
	t, ok, err := st.ServerBackupTarget(r.Context(), r.PathValue("uuid"))
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	if !ok {
		return refuse(http.StatusNotFound, codeBackupTargetUnknown, r.PathValue("uuid"))
	}
	tgt, err := s.catalogue().Open(t)
	if err == nil {
		ctx, cancel := context.WithTimeout(r.Context(), time.Minute)
		err = tgt.Check(ctx)
		cancel()
	}
	if err != nil {
		out := map[string]any{"ok": false}
		sbResult(err).set(out)
		hostKeyAnswer(err, out)
		writeJSON(w, http.StatusOK, out)
		return nil
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// keyView is a key as the API shows it.
type keyView struct {
	UUID        string     `json:"uuid"`
	Label       string     `json:"label"`
	Recipient   string     `json:"recipient"`
	Fingerprint string     `json:"fingerprint"`
	Kind        string     `json:"kind"`
	Pending     bool       `json:"pending"`
	CreatedAt   time.Time  `json:"created_at"`
	ExpiresAt   *time.Time `json:"expires_at"`
}

func viewKey(k store.ServerBackupKey) keyView {
	v := keyView{UUID: k.UUID, Label: k.Label, Recipient: k.Recipient, Fingerprint: k.Fingerprint, Kind: k.Kind, Pending: k.Pending, CreatedAt: k.CreatedAt.UTC()}
	if k.Pending {
		v.ExpiresAt = timeOrNil(k.CreatedAt.Add(store.PendingKeyLifetime))
	}
	return v
}

// listServerBackupKeys handles GET /api/v1/server-backup-keys: the keys,
// the pending ones with their end.
func (s *Server) listServerBackupKeys(w http.ResponseWriter, r *http.Request) error {
	st, err := s.cubeStore()
	if err != nil {
		return err
	}
	keys, err := st.ServerBackupKeys(r.Context())
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	out := []keyView{}
	for _, k := range keys {
		out = append(out, viewKey(k))
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

// confirmHash is the hash a key made keeps of its identity's last six
// characters, bound to its fingerprint; the six are typed back to make it
// a key.
func confirmHash(fingerprint, lastSix string) string {
	sum := sha256.Sum256([]byte("massimo server backup key\n" + fingerprint + "\n" + strings.ToUpper(strings.TrimSpace(lastSix))))
	return hex.EncodeToString(sum[:])
}

// addServerBackupKey handles POST /api/v1/server-backup-keys, the owner's
// alone (D4-A, D17-C): {"label", "recipient"} keeps a recipient of the
// owner's own; {"label", "make": "pq"|"classic"} makes a key, answers its
// identity once, as text and as a key file, and keeps it pending until
// its last six characters are typed back (…/confirm), an hour at most.
// A key of another kind than the box's keys is refused, with why. An
// ssh-ed25519 line pasted without a label is labelled by its comment, a
// fingerprint in it left out (serverbackup.CommentLabel).
func (s *Server) addServerBackupKey(w http.ResponseWriter, r *http.Request) error {
	st, err := s.sbStore()
	if err != nil {
		return err
	}
	var req struct {
		Label     string `json:"label"`
		Recipient string `json:"recipient"`
		Make      string `json:"make"`
	}
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	req.Label = strings.TrimSpace(req.Label)
	if serverbackup.CheckLabel(req.Label) != nil {
		return refuse(http.StatusBadRequest, codeServerBackupKeyLabelBad, serverbackup.MaxLabel)
	}
	var rec serverbackup.Recipient
	var made *serverbackup.Key
	switch {
	case req.Recipient != "" && req.Make != "":
		return fail(http.StatusBadRequest, "give a recipient, or make a key, not both")
	case req.Recipient != "":
		if rec, err = serverbackup.ParseRecipient(req.Recipient); err != nil {
			return refuseSaying(http.StatusBadRequest, err.Error(), codeServerBackupKeyRecipientBad)
		}
	case req.Make == "pq" || req.Make == "classic":
		kind := serverbackup.KindPostQuantum
		if req.Make == "classic" {
			kind = serverbackup.KindX25519
		}
		k, err := serverbackup.GenerateKey(kind)
		if err != nil {
			return fail(http.StatusInternalServerError, "%v", err)
		}
		made, rec = &k, k.Recipient
	default:
		return fail(http.StatusBadRequest, `give "recipient", a public key, or "make": "pq" or "classic"`)
	}
	// A backup key reads every later backup, its password records among it
	// (AP KeyLife v1.3, Block 10).
	if err := s.asks(r, askGive); err != nil {
		return err
	}
	rec.Label = req.Label
	if rec.Label == "" {
		// the comment's label is checked as a typed one is, since Write refuses every backup for a label it would not take;
		// one the owner did not type goes rather than refuse the key
		if rec.Label = serverbackup.CommentLabel(rec.Comment); serverbackup.CheckLabel(rec.Label) != nil {
			rec.Label = ""
		}
	}
	s.sb.keyMu.Lock()
	defer s.sb.keyMu.Unlock()
	keys, err := st.ServerBackupKeys(r.Context())
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	all := []serverbackup.Recipient{rec}
	for _, k := range keys {
		if o, err := serverbackup.ParseRecipient(k.Recipient); err == nil {
			all = append(all, o)
		}
	}
	if err := serverbackup.CheckKinds(all); err != nil {
		return refuseSaying(http.StatusConflict, err.Error(), codeServerBackupKeyKinds)
	}
	hash := ""
	if made != nil {
		hash = confirmHash(rec.Fingerprint, made.Identity[len(made.Identity)-6:])
	}
	k, err := st.AddServerBackupKey(r.Context(), store.ServerBackupKey{Label: rec.Label, Recipient: rec.Line, Fingerprint: rec.Fingerprint, Kind: string(rec.Kind)},
		hash, principalOf(r).userID())
	if err != nil {
		return sbFail(err)
	}
	auditTarget(r, "serverbackup-key:"+k.UUID)
	s.keyFileConfigured(r.Context())
	out := map[string]any{"key": viewKey(k)}
	if made != nil {
		// shown once: secretFields keeps both out of the command's row
		out["identity"], out["key_file"] = made.Identity, string(made.File(s.sbClock().Now()))
	}
	s.wakeServerBackups()
	writeJSON(w, http.StatusCreated, out)
	return nil
}

// confirmServerBackupKey handles POST …/server-backup-keys/{uuid}/confirm,
// {"last_six"}: the identity's last six characters typed back make a key
// made a key. It asks as the add does.
func (s *Server) confirmServerBackupKey(w http.ResponseWriter, r *http.Request) error {
	st, err := s.sbStore()
	if err != nil {
		return err
	}
	var req struct {
		LastSix string `json:"last_six"`
	}
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	if len(strings.TrimSpace(req.LastSix)) != 6 {
		return refuse(http.StatusBadRequest, codeServerBackupKeyLastSix)
	}
	// From here the key reads every later backup, and a key made waits an
	// hour: the password that let it be made may be another by now.
	if err := s.asks(r, askGive); err != nil {
		return err
	}
	keys, err := st.ServerBackupKeys(r.Context())
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	fp := ""
	for _, k := range keys {
		if k.UUID == r.PathValue("uuid") {
			fp = k.Fingerprint
		}
	}
	if fp == "" {
		return refuseSaying(http.StatusNotFound, fmt.Sprintf("no server backup key %q, or its hour is over", r.PathValue("uuid")), codeServerBackupKeyUnknown)
	}
	k, err := st.ConfirmServerBackupKey(r.Context(), r.PathValue("uuid"), confirmHash(fp, req.LastSix))
	if err != nil {
		return sbFail(err)
	}
	s.wakeServerBackups()
	writeJSON(w, http.StatusOK, map[string]any{"key": viewKey(k)})
	return nil
}

// putServerBackupKey handles PUT …/server-backup-keys/{uuid}, the owner's
// alone (AP ServerBackup, Block 14): {"label"} names a key anew, pending
// or not, "" for no label; the backups made later carry it in their
// manifests, those made before the label they were made with. Its change
// line says the label from and to.
func (s *Server) putServerBackupKey(w http.ResponseWriter, r *http.Request) error {
	st, err := s.sbStore()
	if err != nil {
		return err
	}
	var req struct {
		Label *string `json:"label"`
	}
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	if req.Label == nil || serverbackup.CheckLabel(strings.TrimSpace(*req.Label)) != nil {
		return refuse(http.StatusBadRequest, codeServerBackupKeyLabelBad, serverbackup.MaxLabel)
	}
	k, was, err := st.SetServerBackupKeyLabel(r.Context(), r.PathValue("uuid"), strings.TrimSpace(*req.Label))
	if err != nil {
		return sbFail(err)
	}
	auditChange(r, "label", was, k.Label)
	writeJSON(w, http.StatusOK, map[string]any{"key": viewKey(k)})
	return nil
}

// deleteServerBackupKey handles DELETE …/server-backup-keys/{uuid}: later
// backups are not encrypted for it; those made before still are.
func (s *Server) deleteServerBackupKey(w http.ResponseWriter, r *http.Request) error {
	st, err := s.sbStore()
	if err != nil {
		return err
	}
	if err := st.DeleteServerBackupKey(r.Context(), r.PathValue("uuid")); err != nil {
		return sbFail(err)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// holds reports whether u holds every capability of caps, or one that
// includes it, as a check of the API would, for a notification
// (notifiable, admitPush): a regular user, enabled, not past their end
// and of a role not disabled, as principalFor lets one in (AP
// IntegrationLeftovers, D37-A), by the role's set less the capabilities
// disabled for every role, and for a scoped user less what D4-A drops
// (scope.go; a scope that cannot be read holds nothing: the error is
// returned). An integration's user never does: what it is told follows the
// chain of its calls (chainHolds, admitPush, subscriber.bound).
func (s *Server) holds(ctx context.Context, u store.User, caps ...string) (bool, error) {
	now := s.now()
	if u.Disabled || u.IntegrationID != 0 || u.Expired(now) {
		return false, nil
	}
	list, off, roleOff, err := s.opts.Store.Effective(ctx, u.Role, capabilities)
	if err != nil || roleOff {
		return false, err
	}
	set, offSet := setOf(list), setOf(off)
	sc, err := s.scopeOf(ctx, u, now)
	if err != nil {
		return false, err
	}
	if sc != nil {
		if set, err = s.keepScopedFor(ctx, set, u); err != nil {
			return false, err
		}
	}
	for _, c := range caps {
		if !set[c] && !included(set, offSet, c) {
			return false, nil
		}
	}
	return true, nil
}

// chainHolds reports whether a call of u, an integration's user, would
// hold every capability of caps but for its key and its level, for a
// notification (notifiable; AP IntegrationLeftovers, D33-A, D36-A): its
// integration active; u enabled, not past its end and of a role not
// disabled, and so, for the user of one of its identities, the
// integration's own user, the holder of its key, as principalFor reads
// it; and the set their roles leave within the role integration and the
// maximum (withinIntegration), as principalFor and actingFor narrow a
// call, holding read, which its event stream and its push need
// (admittedNow), beside caps. So never a kind of notifyNeeds, the role
// integration holding none of their capabilities nor one that includes
// it.
func (s *Server) chainHolds(ctx context.Context, u store.User, caps ...string) (bool, error) {
	st := s.opts.Store
	integ, ok, err := st.IntegrationByID(ctx, u.IntegrationID)
	if err != nil || !ok || integ.State != store.IntegrationActive {
		return false, err
	}
	chain := []store.User{u}
	if u.ID != integ.UserID {
		own, ok, err := st.UserByID(ctx, integ.UserID)
		if err != nil || !ok {
			return false, err
		}
		chain = append(chain, own)
	}
	now := s.now()
	set, off := setOf(capabilities), map[string]bool{}
	for _, v := range chain {
		if v.Disabled || v.Expired(now) {
			return false, nil
		}
		list, roleOff, disabled, err := st.Effective(ctx, v.Role, capabilities)
		if err != nil || disabled {
			return false, err
		}
		set, off = intersect(set, list), union(off, roleOff)
	}
	set = withinIntegration(set, integ)
	for _, c := range append([]string{"read"}, caps...) {
		if !set[c] && !included(set, off, c) {
			return false, nil
		}
	}
	return true, nil
}

// notifyNeeds are the notifications only a holder of a capability gets,
// beside notifications, which every notification needs (notifyCaps): the
// user they are for, asked at each delivery (notifiable: holds,
// chainHolds), and
// through an integration the chain of the call too, on its subscription
// and its event stream (admitPush, heldNeeds; AP IntegrationLeftovers,
// D4-A).
var notifyNeeds = map[string]string{notify.KindServerBackupFailed: "backup.retry"}

// notifyCaps are the capabilities a notification of kind needs wherever
// it goes (AP IntegrationLeftovers, D9-A): notifications, and for a kind
// of notifyNeeds its own beside it.
func notifyCaps(kind string) []string {
	if c, ok := notifyNeeds[kind]; ok {
		return []string{"notifications", c}
	}
	return []string{"notifications"}
}

// heldNeeds are the capabilities a notification needs that the caller p
// holds as every bound left them, notifications and those of
// notifyNeeds, for its event stream (subscriber.holds): through an
// integration what its chain leaves, so none of notifyNeeds while the
// role integration's ceiling holds none; a limited session's none that
// needs its second factor.
func heldNeeds(p *principal) map[string]bool {
	out := map[string]bool{}
	if p.has("notifications") {
		out["notifications"] = true
	}
	for _, c := range notifyNeeds {
		if p.has(c) {
			out[c] = true
		}
	}
	return out
}
